package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"nexus-feed/backend/pkg/database"
)

var (
	errNotFound   = errors.New("not found")
	errEmailTaken = errors.New("email already registered")
)

// User is an account as shown to its owner.
type User struct {
	ID    int64  `json:"-"`
	Email string `json:"email"`
}

type store struct {
	db *database.DB
}

func (s *store) createUser(ctx context.Context, email, passwordHash string) (User, error) {
	user := User{Email: email}
	err := s.db.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`,
		email, passwordHash).Scan(&user.ID)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return User{}, errEmailTaken
	}
	return user, err
}

func (s *store) userByEmail(ctx context.Context, email string) (user User, passwordHash string, err error) {
	err = s.db.QueryRow(ctx,
		`SELECT id, email, password_hash FROM users WHERE email = $1`,
		email).Scan(&user.ID, &user.Email, &passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errNotFound
	}
	return user, passwordHash, err
}

func (s *store) createSession(ctx context.Context, tokenHash []byte, userID int64, expiresAt time.Time) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, userID, expiresAt)
	return err
}

func (s *store) userBySession(ctx context.Context, tokenHash []byte) (User, error) {
	var user User
	err := s.db.QueryRow(ctx,
		`SELECT u.id, u.email FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`,
		tokenHash).Scan(&user.ID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		err = errNotFound
	}
	return user, err
}

func (s *store) deleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *store) deleteExpiredSessions(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	return err
}
