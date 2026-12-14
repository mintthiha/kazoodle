package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/postgres/db"
)

// emailConstraint is the rule that one email has one account, as named in
// migrations/00001_accounts.sql.
const emailConstraint = "accounts_email_unique"

// uniqueViolation is Postgres's error code for breaking a UNIQUE rule.
const uniqueViolation = "23505"

// AccountStore keeps accounts and sessions in Postgres. It is an auth.Store.
type AccountStore struct {
	q *db.Queries
}

// Go never asks a type to say which interfaces it implements, so a mistake
// would only show up where the store is used. This line makes the compiler
// check it here.
var _ auth.Store = (*AccountStore)(nil)

// NewAccountStore returns an AccountStore that uses pool.
func NewAccountStore(pool *pgxpool.Pool) *AccountStore {
	return &AccountStore{q: db.New(pool)}
}

// CreateAccount implements auth.Store. It does not look for the email first:
// another signup could slip in between the look and the insert. The insert is
// simply tried, and the database refuses the second one.
func (s *AccountStore) CreateAccount(ctx context.Context, a auth.Account) error {
	err := s.q.CreateAccount(ctx, db.CreateAccountParams{
		ID:           a.ID,
		Email:        a.Email,
		DisplayName:  a.DisplayName,
		PasswordHash: a.PasswordHash,
		CreatedAt:    a.CreatedAt,
		Avatar:       a.Avatar,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == emailConstraint {
		return auth.ErrEmailTaken
	}
	return err
}

// AccountByEmail implements auth.Store.
func (s *AccountStore) AccountByEmail(ctx context.Context, email string) (auth.Account, error) {
	return toAccount(s.q.AccountByEmail(ctx, email))
}

// SetAvatar implements auth.Store. One UPDATE both changes the row and returns
// it, so nothing can change it in between.
func (s *AccountStore) SetAvatar(ctx context.Context, accountID, avatar string) (auth.Account, error) {
	return toAccount(s.q.SetAvatar(ctx, db.SetAvatarParams{ID: accountID, Avatar: avatar}))
}

// CreateSession implements auth.Store. It also clears out the account's expired
// sessions, which would otherwise stay for ever: a browser that has dropped its
// cookie never comes back to have its session looked up.
func (s *AccountStore) CreateSession(ctx context.Context, sess auth.Session) error {
	if err := s.q.DeleteExpiredSessions(ctx, sess.AccountID); err != nil {
		return err
	}
	return s.q.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: sess.TokenHash[:], // [:] views the fixed-size array as a slice
		AccountID: sess.AccountID,
		ExpiresAt: sess.ExpiresAt,
	})
}

// AccountBySession implements auth.Store.
func (s *AccountStore) AccountBySession(ctx context.Context, h auth.TokenHash, now time.Time) (auth.Account, error) {
	return toAccount(s.q.AccountBySession(ctx, db.AccountBySessionParams{TokenHash: h[:], Now: now}))
}

// DeleteSession implements auth.Store.
func (s *AccountStore) DeleteSession(ctx context.Context, h auth.TokenHash) error {
	return s.q.DeleteSession(ctx, h[:])
}

// toAccount turns a query's answer into what auth.Store promises: the domain's
// own type, and ErrNotFound when there was no row. It takes both results of a
// query so that the calls above can pass them straight in.
func toAccount(row db.Account, err error) (auth.Account, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Account{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.Account{}, err
	}
	return auth.Account{
		ID:           row.ID,
		Email:        row.Email,
		DisplayName:  row.DisplayName,
		PasswordHash: row.PasswordHash,
		CreatedAt:    row.CreatedAt,
		Avatar:       row.Avatar,
	}, nil
}
