package auth

import "errors"

// Problems with what the person typed, or with who they say they are. All of
// them are expected, and the HTTP layer turns each into a code for the client.
var (
	// ErrInvalidEmail — the email is not shaped like an email address.
	ErrInvalidEmail = errors.New("invalid email address")
	// ErrPasswordTooShort — fewer than minPasswordChars characters.
	ErrPasswordTooShort = errors.New("password is too short")
	// ErrPasswordTooLong — more than maxPasswordBytes bytes.
	ErrPasswordTooLong = errors.New("password is too long")
	// ErrEmailTaken — an account with this email already exists.
	ErrEmailTaken = errors.New("email is already registered")
	// ErrInvalidCredentials — wrong password or no such account. It never says
	// which, because that would tell a stranger who has an account.
	ErrInvalidCredentials = errors.New("wrong email or password")
	// ErrTooManyAttempts — this email has had too many recent login attempts.
	ErrTooManyAttempts = errors.New("too many login attempts")
	// ErrInvalidAvatar — the avatar is not shaped like an avatar's name.
	ErrInvalidAvatar = errors.New("invalid avatar")
	// ErrNoSession — the token is missing, unknown, expired or logged out.
	ErrNoSession = errors.New("no such session")
)

// ErrNotFound is what a Store returns when nothing matches a lookup.
var ErrNotFound = errors.New("not found")
