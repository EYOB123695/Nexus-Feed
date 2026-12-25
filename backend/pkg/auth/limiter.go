package auth

import (
	"sync"
	"time"
)

// limiter allows a number of attempts per key within a time window.
// It lives in memory, so counts reset on restart and are not shared between servers.
type limiter struct {
	max    int
	window time.Duration
	now    func() time.Time

	mu       sync.Mutex
	attempts map[string]attempt
}

type attempt struct {
	count   int
	resetAt time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, now: time.Now, attempts: make(map[string]attempt)}
}

// allow records an attempt and reports whether it is within the limit.
func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	current := l.attempts[key]
	if !now.Before(current.resetAt) {
		current = attempt{resetAt: now.Add(l.window)}
	}
	if current.count >= l.max {
		return false
	}
	current.count++
	l.attempts[key] = current
	return true
}

// reset forgets a key's attempts.
func (l *limiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// purge removes expired keys so the map cannot grow forever.
func (l *limiter) purge() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for key, current := range l.attempts {
		if !now.Before(current.resetAt) {
			delete(l.attempts, key)
		}
	}
}
