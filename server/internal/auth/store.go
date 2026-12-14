package auth

import (
	"context"
	"time"
)

// Account is one registered person.
type Account struct {
	ID string
	// Email is always in normalized form; see normalizeEmail.
	Email       string
	DisplayName string
	// Avatar names the character they picked; empty until they pick one.
	Avatar string
	// PasswordHash is a bcrypt hash. It must never be logged or sent anywhere.
	PasswordHash []byte
	CreatedAt    time.Time
}

// Session is one logged-in browser. One account may have several.
type Session struct {
	// TokenHash identifies the session. The token itself is only ever held by
	// the browser; see hashToken.
	TokenHash TokenHash
	AccountID string
	ExpiresAt time.Time
}

// Store is where accounts and sessions are kept. Implementations are called
// from many request goroutines at once, so they must be safe for concurrent
// use.
type Store interface {
	// CreateAccount saves a new account. It returns ErrEmailTaken if the email
	// is in use. That check and the save must be a single atomic step (in SQL, a
	// UNIQUE constraint), or two signups at the same moment could both succeed.
	CreateAccount(ctx context.Context, a Account) error

	// AccountByEmail looks an account up by normalized email. It returns
	// ErrNotFound if there is none.
	AccountByEmail(ctx context.Context, email string) (Account, error)

	// SetAvatar changes an account's avatar and returns the changed account. It
	// returns ErrNotFound if there is no such account.
	SetAvatar(ctx context.Context, accountID, avatar string) (Account, error)

	// CreateSession saves a new session.
	CreateSession(ctx context.Context, s Session) error

	// AccountBySession returns the account a session belongs to. It returns
	// ErrNotFound if there is no such session, or if it has expired by now.
	AccountBySession(ctx context.Context, h TokenHash, now time.Time) (Account, error)

	// DeleteSession ends a session. Ending one that does not exist is not an
	// error, so logging out twice is harmless.
	DeleteSession(ctx context.Context, h TokenHash) error
}
