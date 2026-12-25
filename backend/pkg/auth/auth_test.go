package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nexus-feed/backend/pkg/database"
	"nexus-feed/backend/pkg/database/dbtest"
)

func TestPasswordHash(t *testing.T) {
	ctx := context.Background()
	h := newPasswordHasher(2)
	first, err := h.hash(ctx, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	second, _ := h.hash(ctx, "correct horse")
	if first == second {
		t.Error("two hashes of one password are equal, so the salt is not random")
	}
	if strings.Contains(first, "correct horse") {
		t.Error("the hash contains the password")
	}
	if ok, err := h.verify(ctx, "correct horse", first); !ok || err != nil {
		t.Errorf("right password: %v, %v", ok, err)
	}
	if ok, err := h.verify(ctx, "wrong horse", first); ok || err != nil {
		t.Errorf("wrong password: %v, %v", ok, err)
	}
	if ok, err := h.verify(ctx, "x", "not a hash"); ok || err == nil {
		t.Error("accepted an unreadable hash")
	}
}

func TestHasherWaitsForFreeSlot(t *testing.T) {
	h := newPasswordHasher(1)
	h.acquire(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := h.hash(ctx, "password"); err == nil {
		t.Error("hashed without a free slot")
	}
}

func TestLimiter(t *testing.T) {
	now := time.Now()
	l := newLimiter(2, time.Minute)
	l.now = func() time.Time { return now }

	if !l.allow("a") || !l.allow("a") || l.allow("a") {
		t.Error("want exactly 2 attempts")
	}
	if !l.allow("b") {
		t.Error("one key used up another key's attempts")
	}
	now = now.Add(time.Minute)
	if !l.allow("a") {
		t.Error("still blocked after the window")
	}
	now = now.Add(time.Minute)
	l.purge()
	if len(l.attempts) != 0 {
		t.Errorf("%d expired keys left", len(l.attempts))
	}
}

func TestCheckNewCredentials(t *testing.T) {
	tests := []struct {
		name, email, password string
		valid                 bool
	}{
		{"valid", "a@example.com", "12345678", true},
		{"non-Latin password", "a@example.com", "የይለፍቃልነው", true},
		{"short password", "a@example.com", "1234567", false},
		{"long password", "a@example.com", strings.Repeat("a", 129), false},
		{"no address", "nope", "12345678", false},
		{"display name", "Ann <a@example.com>", "12345678", false},
		{"long email", strings.Repeat("a", 250) + "@example.com", "12345678", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if message := checkNewCredentials(credentials{tt.email, tt.password}); (message == "") != tt.valid {
				t.Errorf("message = %q, want valid: %v", message, tt.valid)
			}
		})
	}
}

func TestWithoutDatabase(t *testing.T) {
	db, _ := database.Open("")
	s, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	if status, _, _ := call(t, s, "GET", "/api/auth/me", "", nil, nil); status != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", status)
	}
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	s, err := New(dbtest.Open(t))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func call(t *testing.T, s *Service, method, path, body string, cookie *http.Cookie, headers map[string]string) (int, *http.Cookie, string) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	res := w.Result()
	text, _ := io.ReadAll(res.Body)
	for _, c := range res.Cookies() {
		if c.Name == cookieName {
			return res.StatusCode, c, string(text)
		}
	}
	return res.StatusCode, nil, string(text)
}

func newCredentials() (email, body string) {
	email = strings.ToLower(rand.Text()) + "@example.com"
	encoded, _ := json.Marshal(credentials{email, "long enough"})
	return email, string(encoded)
}

func TestAccountLifecycle(t *testing.T) {
	s := newTestService(t)
	email, body := newCredentials()

	status, cookie, text := call(t, s, "POST", "/api/auth/signup", body, nil, nil)
	if status != http.StatusCreated || cookie == nil || !strings.Contains(text, email) {
		t.Fatalf("signup = %d %v %s", status, cookie, text)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie is missing a protection: %+v", cookie)
	}
	if strings.Contains(text, "password") || strings.Contains(text, "argon2") {
		t.Errorf("response leaks password data: %s", text)
	}
	if _, _, text := call(t, s, "GET", "/api/auth/me", "", cookie, nil); !strings.Contains(text, email) {
		t.Errorf("me = %s, want the new user", text)
	}

	if status, _, _ := call(t, s, "POST", "/api/auth/signup", body, nil, nil); status != http.StatusConflict {
		t.Errorf("second signup = %d, want 409", status)
	}

	if status, _, _ := call(t, s, "POST", "/api/auth/logout", "", cookie, nil); status != http.StatusNoContent {
		t.Errorf("logout = %d, want 204", status)
	}
	// The old cookie must be useless even if someone kept a copy.
	if _, _, text := call(t, s, "GET", "/api/auth/me", "", cookie, nil); !strings.Contains(text, `"user":null`) {
		t.Errorf("me after logout = %s, want no user", text)
	}

	status, second, _ := call(t, s, "POST", "/api/auth/login", body, nil, nil)
	if status != http.StatusOK || second == nil || second.Value == cookie.Value {
		t.Errorf("login = %d, want 200 with a new session", status)
	}
}

func TestEmailIgnoresCaseAndSpaces(t *testing.T) {
	s := newTestService(t)
	email, body := newCredentials()
	call(t, s, "POST", "/api/auth/signup", body, nil, nil)
	login := strings.Replace(body, email, "  "+strings.ToUpper(email)+" ", 1)
	if status, _, text := call(t, s, "POST", "/api/auth/login", login, nil, nil); status != http.StatusOK {
		t.Errorf("login = %d %s, want 200", status, text)
	}
}

func TestWrongLoginsLookTheSameAndAreLimited(t *testing.T) {
	s := newTestService(t)
	_, body := newCredentials()
	call(t, s, "POST", "/api/auth/signup", body, nil, nil)
	wrong := strings.Replace(body, "long enough", "wrong password", 1)
	_, unknown := newCredentials()

	wrongStatus, _, wrongText := call(t, s, "POST", "/api/auth/login", wrong, nil, nil)
	unknownStatus, _, unknownText := call(t, s, "POST", "/api/auth/login", unknown, nil, nil)
	if wrongStatus != http.StatusUnauthorized || wrongStatus != unknownStatus || wrongText != unknownText {
		t.Errorf("a wrong password (%d %s) and an unknown email (%d %s) must look the same",
			wrongStatus, wrongText, unknownStatus, unknownText)
	}

	for i := 0; i < 9; i++ {
		call(t, s, "POST", "/api/auth/login", wrong, nil, nil)
	}
	if status, _, _ := call(t, s, "POST", "/api/auth/login", body, nil, nil); status != http.StatusTooManyRequests {
		t.Errorf("11th attempt = %d, want 429", status)
	}
}

func TestExpiredSession(t *testing.T) {
	s := newTestService(t)
	_, body := newCredentials()
	_, cookie, _ := call(t, s, "POST", "/api/auth/signup", body, nil, nil)
	if _, err := s.db.Exec(t.Context(),
		`UPDATE sessions SET expires_at = now() - interval '1 second' WHERE token_hash = $1`,
		hashToken(cookie.Value)); err != nil {
		t.Fatal(err)
	}
	if _, _, text := call(t, s, "GET", "/api/auth/me", "", cookie, nil); !strings.Contains(text, `"user":null`) {
		t.Errorf("me = %s, want no user", text)
	}
}

func TestOtherSitesCannotPost(t *testing.T) {
	s := newTestService(t)
	_, body := newCredentials()
	status, _, _ := call(t, s, "POST", "/api/auth/signup", body, nil, map[string]string{"Sec-Fetch-Site": "cross-site"})
	if status != http.StatusForbidden {
		t.Errorf("cross-site signup = %d, want 403", status)
	}
}

func TestRequireUser(t *testing.T) {
	s := newTestService(t)
	email, body := newCredentials()
	_, cookie, _ := call(t, s, "POST", "/api/auth/signup", body, nil, nil)

	handler := s.RequireUser(func(w http.ResponseWriter, r *http.Request, user User) {
		io.WriteString(w, user.Email)
	})
	request := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := request(cookie); w.Code != http.StatusOK || w.Body.String() != email {
		t.Errorf("signed in = %d %s, want %s", w.Code, w.Body, email)
	}
	for name, cookie := range map[string]*http.Cookie{"visitor": nil, "made-up session": {Name: cookieName, Value: "x"}} {
		if w := request(cookie); w.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d, want 401", name, w.Code)
		}
	}
}
