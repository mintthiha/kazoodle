package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// SessionLifetime is how long a login lasts before the password is needed again.
const SessionLifetime = 30 * 24 * time.Hour

// passwordCost sets how slow bcrypt is; each step up doubles the work. Slow is
// the point: it is what makes guessing from a stolen database impractical.
const passwordCost = 12

// Service holds the account rules. It is safe for concurrent use.
type Service struct {
	store    Store
	throttle *throttle
	now      func() time.Time // replaced in tests
	cost     int              // bcrypt cost; lowered in tests

	// decoyHash is checked when a login names an unknown email. See LogIn.
	decoyHash []byte
}

// NewService returns a Service that keeps its accounts in store.
func NewService(store Store) (*Service, error) {
	return newService(store, time.Now, passwordCost)
}

// newService is NewService with the clock and bcrypt cost exposed for tests.
func newService(store Store, now func() time.Time, cost int) (*Service, error) {
	decoy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), cost)
	if err != nil {
		return nil, fmt.Errorf("hashing decoy password: %w", err)
	}
	return &Service{
		store:     store,
		throttle:  newThrottle(),
		now:       now,
		cost:      cost,
		decoyHash: decoy,
	}, nil
}

// SignUp creates an account and logs it in, returning the new session's token.
// It returns ErrInvalidEmail, ErrPasswordTooShort, ErrPasswordTooLong or
// ErrEmailTaken if the details are not usable.
func (s *Service) SignUp(ctx context.Context, email, password, displayName string) (Account, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Account{}, "", err
	}
	if err := checkPassword(password); err != nil {
		return Account{}, "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return Account{}, "", fmt.Errorf("hashing password: %w", err)
	}
	a := Account{
		ID:           rand.Text(),
		Email:        email,
		DisplayName:  cleanDisplayName(displayName),
		PasswordHash: hash,
		CreatedAt:    s.now(),
	}
	if err := s.store.CreateAccount(ctx, a); err != nil {
		return Account{}, "", fmt.Errorf("creating account: %w", err)
	}
	token, err := s.startSession(ctx, a.ID)
	if err != nil {
		return Account{}, "", err
	}
	return a, token, nil
}

// LogIn checks an email and password and returns the account with a new
// session's token. It returns ErrInvalidCredentials if they do not match an
// account, and ErrTooManyAttempts if this email has been tried too often.
func (s *Service) LogIn(ctx context.Context, email, password string) (Account, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Account{}, "", ErrInvalidCredentials // no account can have it
	}
	if !s.throttle.allow(email, s.now()) {
		return Account{}, "", ErrTooManyAttempts
	}

	a, err := s.store.AccountByEmail(ctx, email)
	found := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Account{}, "", fmt.Errorf("looking up account: %w", err)
	}
	// Do the slow check even when there is no account. Otherwise an unknown
	// email would be answered noticeably faster than a wrong password, and the
	// response time alone would reveal who is registered.
	hash := a.PasswordHash
	if !found {
		hash = s.decoyHash
	}
	matches := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	if !found || !matches {
		return Account{}, "", ErrInvalidCredentials
	}

	s.throttle.reset(email)
	token, err := s.startSession(ctx, a.ID)
	if err != nil {
		return Account{}, "", err
	}
	return a, token, nil
}

// LogOut ends the session a token belongs to. An unknown token is not an error.
func (s *Service) LogOut(ctx context.Context, token string) error {
	if err := s.store.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("ending session: %w", err)
	}
	return nil
}

// Authenticate returns the account a session token belongs to, or ErrNoSession
// if the token does not name a live session.
func (s *Service) Authenticate(ctx context.Context, token string) (Account, error) {
	a, err := s.store.AccountBySession(ctx, hashToken(token), s.now())
	if errors.Is(err, ErrNotFound) {
		return Account{}, ErrNoSession
	}
	if err != nil {
		return Account{}, fmt.Errorf("looking up session: %w", err)
	}
	return a, nil
}

// SetAvatar changes the avatar of the account a session token belongs to, and
// returns the changed account. It returns ErrNoSession if the token does not
// name a live session, and ErrInvalidAvatar if the avatar is not usable.
func (s *Service) SetAvatar(ctx context.Context, token, avatar string) (Account, error) {
	a, err := s.Authenticate(ctx, token)
	if err != nil {
		return Account{}, err
	}
	if err := checkAvatar(avatar); err != nil {
		return Account{}, err
	}
	a, err = s.store.SetAvatar(ctx, a.ID, avatar)
	if err != nil {
		return Account{}, fmt.Errorf("setting avatar: %w", err)
	}
	return a, nil
}

// startSession saves a new session for an account and returns its token. This
// is the only moment the server has the token itself.
func (s *Service) startSession(ctx context.Context, accountID string) (string, error) {
	token := newToken()
	err := s.store.CreateSession(ctx, Session{
		TokenHash: hashToken(token),
		AccountID: accountID,
		ExpiresAt: s.now().Add(SessionLifetime),
	})
	if err != nil {
		return "", fmt.Errorf("starting session: %w", err)
	}
	return token, nil
}
