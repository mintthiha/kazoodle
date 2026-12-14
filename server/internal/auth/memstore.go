package auth

import (
	"context"
	"sync"
	"time"
)

// MemStore is a Store that keeps everything in memory, so every account is
// gone when the server stops. It is for tests, and for running the server with
// no database.
type MemStore struct {
	// mu guards all three maps. Each HTTP request runs on its own goroutine, and Go
	// maps crash the process if one goroutine writes while another reads. A
	// mutex is enough here because these are plain lookups with no coordination
	// to do; a room, which has both, uses a channel instead.
	mu        sync.Mutex
	accounts  map[string]Account // by account ID
	idByEmail map[string]string
	sessions  map[TokenHash]Session
}

// NewMemStore returns an empty MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		accounts:  make(map[string]Account),
		idByEmail: make(map[string]string),
		sessions:  make(map[TokenHash]Session),
	}
}

// CreateAccount implements Store.
func (s *MemStore) CreateAccount(_ context.Context, a Account) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.idByEmail[a.Email]; taken {
		return ErrEmailTaken
	}
	s.accounts[a.ID] = a
	s.idByEmail[a.Email] = a.ID
	return nil
}

// AccountByEmail implements Store.
func (s *MemStore) AccountByEmail(_ context.Context, email string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.idByEmail[email]
	if !ok {
		return Account{}, ErrNotFound
	}
	return s.accounts[id], nil
}

// SetAvatar implements Store.
func (s *MemStore) SetAvatar(_ context.Context, accountID, avatar string) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[accountID]
	if !ok {
		return Account{}, ErrNotFound
	}
	// a is a copy: the map holds Account values, not pointers to them. Changing
	// the copy does nothing to the map until it is put back.
	a.Avatar = avatar
	s.accounts[accountID] = a
	return a, nil
}

// CreateSession implements Store.
func (s *MemStore) CreateSession(_ context.Context, sess Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sess.TokenHash] = sess
	return nil
}

// AccountBySession implements Store. An expired session is dropped when it is
// looked up.
func (s *MemStore) AccountBySession(_ context.Context, h TokenHash, now time.Time) (Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[h]
	if !ok {
		return Account{}, ErrNotFound
	}
	if !now.Before(sess.ExpiresAt) {
		delete(s.sessions, h)
		return Account{}, ErrNotFound
	}
	return s.accounts[sess.AccountID], nil
}

// DeleteSession implements Store.
func (s *MemStore) DeleteSession(_ context.Context, h TokenHash) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, h)
	return nil
}
