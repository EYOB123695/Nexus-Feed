package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id settings recommended by OWASP: 19 MiB of memory, 2 passes, 1 thread.
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

// passwordHasher limits how many hashes run at once, because each one uses 19 MiB of memory
// and the market data engine shares the same process.
type passwordHasher struct {
	slots chan struct{}
}

func newPasswordHasher(maxConcurrent int) *passwordHasher {
	return &passwordHasher{slots: make(chan struct{}, maxConcurrent)}
}

func (h *passwordHasher) acquire(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *passwordHasher) release() { <-h.slots }

// hash returns the password's Argon2id hash with its settings and a new random salt.
func (h *passwordHasher) hash(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()

	salt := make([]byte, argonSaltLen)
	rand.Read(salt) // Never fails since Go 1.24.
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads, encode(salt), encode(key)), nil
}

// verify reports whether the password matches a hash made by hash.
func (h *passwordHasher) verify(ctx context.Context, password, encoded string) (bool, error) {
	var version int
	var memory, passes uint32
	var threads uint8
	var saltAndKey string
	if _, err := fmt.Sscanf(encoded, "$argon2id$v=%d$m=%d,t=%d,p=%d$%s",
		&version, &memory, &passes, &threads, &saltAndKey); err != nil {
		return false, fmt.Errorf("unreadable password hash: %w", err)
	}
	if version != argon2.Version {
		return false, fmt.Errorf("unsupported argon2 version %d", version)
	}
	salt, key, err := decodeSaltAndKey(saltAndKey)
	if err != nil {
		return false, err
	}

	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()

	got := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

func decodeSaltAndKey(encoded string) (salt, key []byte, err error) {
	saltText, keyText, found := strings.Cut(encoded, "$")
	if !found {
		return nil, nil, errors.New("password hash has no key")
	}
	if salt, err = base64.RawStdEncoding.DecodeString(saltText); err != nil {
		return nil, nil, fmt.Errorf("bad password salt: %w", err)
	}
	if key, err = base64.RawStdEncoding.DecodeString(keyText); err != nil {
		return nil, nil, fmt.Errorf("bad password key: %w", err)
	}
	return salt, key, nil
}
