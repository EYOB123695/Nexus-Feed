// Package auth provides email and password accounts with sessions stored in PostgreSQL.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/web"
)

const (
	cookieName        = "nexus_session"
	sessionLifetime   = 30 * 24 * time.Hour
	minPasswordLength = 8
	maxPasswordLength = 128
	maxEmailLength    = 254
	requestTimeout    = 10 * time.Second
)

// Service serves the /api/auth/ endpoints.
type Service struct {
	db     *database.DB
	store  *store
	hasher *passwordHasher
	logins *limiter
	// signups counts all sign-ups together, to slow down automated account creation.
	signups *limiter
	// decoyHash is checked for unknown emails so they take as long as wrong passwords.
	decoyHash string
	handler   http.Handler
}

// New creates the service. Every endpoint answers 503 until the database is ready.
func New(db *database.DB) (*Service, error) {
	s := &Service{
		db:      db,
		store:   &store{db: db},
		hasher:  newPasswordHasher(4),
		logins:  newLimiter(10, 15*time.Minute),
		signups: newLimiter(60, time.Hour),
	}

	decoyHash, err := s.hasher.hash(context.Background(), rand.Text())
	if err != nil {
		return nil, err
	}
	s.decoyHash = decoyHash

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/signup", s.signUp)
	mux.HandleFunc("POST /api/auth/login", s.logIn)
	mux.HandleFunc("POST /api/auth/logout", s.logOut)
	mux.HandleFunc("GET /api/auth/me", s.me)
	s.handler = s.protect(mux)
	return s, nil
}

// Run removes expired data every hour until ctx is canceled.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.logins.purge()
			s.signups.purge()
			if err := s.store.deleteExpiredSessions(ctx); err != nil {
				log.Printf("[Auth] Could not delete expired sessions: %v", err)
			}
		}
	}
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// RequireUser serves next only to signed-in users.
func (s *Service) RequireUser(next func(http.ResponseWriter, *http.Request, User)) http.Handler {
	return s.protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := s.currentUser(r)
		if errors.Is(err, errNotFound) {
			web.Error(w, http.StatusUnauthorized, "Sign in to continue.")
			return
		}
		if err != nil {
			web.Fail(w, "find session", err)
			return
		}
		next(w, r, user)
	}))
}

// protect applies the rules shared by every endpoint that uses account data.
func (s *Service) protect(next http.Handler) http.Handler {
	// Rejects state-changing requests that a browser sends on behalf of another site.
	next = http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !s.db.Ready() {
			web.Error(w, http.StatusServiceUnavailable, "Accounts are not available right now. Try again in a minute.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// readCredentials parses the request body. On failure it writes the response and returns false.
func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var input credentials
	if !web.ReadJSON(w, r, &input) {
		return credentials{}, false
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	return input, true
}

// checkNewCredentials returns a message for the user, or an empty string when valid.
func checkNewCredentials(input credentials) string {
	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email || len(input.Email) > maxEmailLength {
		return "Enter a valid email address."
	}
	switch length := utf8.RuneCountInString(input.Password); {
	case length < minPasswordLength:
		return fmt.Sprintf("Use at least %d characters for your password.", minPasswordLength)
	case length > maxPasswordLength:
		return fmt.Sprintf("Use at most %d characters for your password.", maxPasswordLength)
	}
	return ""
}

func (s *Service) signUp(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if message := checkNewCredentials(input); message != "" {
		web.Error(w, http.StatusUnprocessableEntity, message)
		return
	}
	if !s.signups.allow("all") {
		web.Error(w, http.StatusTooManyRequests, "Too many new accounts right now. Try again later.")
		return
	}

	passwordHash, err := s.hasher.hash(r.Context(), input.Password)
	if err != nil {
		web.Fail(w, "hash password", err)
		return
	}
	user, err := s.store.createUser(r.Context(), input.Email, passwordHash)
	if errors.Is(err, errEmailTaken) {
		web.Error(w, http.StatusConflict, "This email already has an account. Sign in instead.")
		return
	}
	if err != nil {
		web.Fail(w, "create user", err)
		return
	}
	s.startSession(w, r, user, http.StatusCreated)
}

func (s *Service) logIn(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if len(input.Email) > maxEmailLength || utf8.RuneCountInString(input.Password) > maxPasswordLength {
		web.Error(w, http.StatusUnauthorized, "Wrong email or password.")
		return
	}
	if !s.logins.allow(input.Email) {
		web.Error(w, http.StatusTooManyRequests, "Too many attempts. Try again in 15 minutes.")
		return
	}

	user, passwordHash, err := s.store.userByEmail(r.Context(), input.Email)
	known := err == nil
	if errors.Is(err, errNotFound) {
		passwordHash = s.decoyHash
	} else if err != nil {
		web.Fail(w, "find user", err)
		return
	}
	matches, err := s.hasher.verify(r.Context(), input.Password, passwordHash)
	if err != nil {
		web.Fail(w, "check password", err)
		return
	}
	if !known || !matches {
		web.Error(w, http.StatusUnauthorized, "Wrong email or password.")
		return
	}

	s.logins.reset(input.Email)
	s.startSession(w, r, user, http.StatusOK)
}

func (s *Service) logOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := s.store.deleteSession(r.Context(), hashToken(cookie.Value)); err != nil {
			web.Fail(w, "delete session", err)
			return
		}
	}
	setSessionCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// me returns the signed-in user, or null for visitors.
func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	user, err := s.currentUser(r)
	if errors.Is(err, errNotFound) {
		writeUser(w, http.StatusOK, nil)
		return
	}
	if err != nil {
		web.Fail(w, "find session", err)
		return
	}
	writeUser(w, http.StatusOK, &user)
}

// currentUser returns errNotFound for visitors.
func (s *Service) currentUser(r *http.Request) (User, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, errNotFound
	}
	return s.store.userBySession(r.Context(), hashToken(cookie.Value))
}

func (s *Service) startSession(w http.ResponseWriter, r *http.Request, user User, status int) {
	raw := make([]byte, 32)
	rand.Read(raw) // Never fails since Go 1.24.
	token := base64.RawURLEncoding.EncodeToString(raw)

	if err := s.store.createSession(r.Context(), hashToken(token), user.ID, time.Now().Add(sessionLifetime)); err != nil {
		web.Fail(w, "create session", err)
		return
	}
	setSessionCookie(w, token, int(sessionLifetime.Seconds()))
	writeUser(w, status, &user)
}

// hashToken needs no salt or slow hash because tokens are 256 random bits.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true, // Browsers also accept this on http://localhost.
		SameSite: http.SameSiteLaxMode,
	})
}

func writeUser(w http.ResponseWriter, status int, user *User) {
	web.JSON(w, status, map[string]*User{"user": user})
}
