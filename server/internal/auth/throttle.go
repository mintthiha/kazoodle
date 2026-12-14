package auth

import (
	"sync"
	"time"
)

const (
	// maxAttempts is how many logins one email may try per attemptWindow. Enough
	// for someone hunting for the right password, useless for guessing one.
	maxAttempts   = 10
	attemptWindow = 15 * time.Minute
)

// throttle limits login attempts per email. It lives in this process's memory,
// so it starts afresh on a restart and is not shared between servers.
type throttle struct {
	// mu guards the fields below; logins arrive on many goroutines at once.
	mu        sync.Mutex
	attempts  map[string]attemptCount
	lastSweep time.Time
}

// attemptCount is the attempts made in the window that began at start.
type attemptCount struct {
	n     int
	start time.Time
}

// newThrottle returns a throttle with no attempts recorded.
func newThrottle() *throttle {
	return &throttle{attempts: make(map[string]attemptCount)}
}

// allow records an attempt and reports whether it may go ahead. The attempt is
// counted before the password is checked, not after it fails, so a burst of
// simultaneous guesses cannot all slip through before the first is recorded.
func (t *throttle) allow(email string, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sweep(now)

	// A missing key gives the zero attemptCount, whose start is long past, so a
	// new email and an expired window take the same path.
	c := t.attempts[email]
	if now.Sub(c.start) >= attemptWindow {
		c = attemptCount{start: now}
	}
	if c.n >= maxAttempts {
		return false
	}
	c.n++
	t.attempts[email] = c // c is a copy, so it has to be written back
	return true
}

// reset forgets an email's attempts, after a successful login.
func (t *throttle) reset(email string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.attempts, email)
}

// sweep drops expired entries, at most once per window, so made-up emails
// cannot grow the map for ever. The caller must hold mu.
func (t *throttle) sweep(now time.Time) {
	if now.Sub(t.lastSweep) < attemptWindow {
		return
	}
	t.lastSweep = now
	for email, c := range t.attempts {
		if now.Sub(c.start) >= attemptWindow {
			delete(t.attempts, email)
		}
	}
}
