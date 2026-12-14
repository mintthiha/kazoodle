// Package storetest checks that an auth.Store keeps its promises. Every
// implementation runs the same tests, so the in-memory one used in development
// cannot drift away from the real database.
package storetest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/mintthiha/party-games/server/internal/auth"
)

// sam returns a complete account. The time is in whole seconds because Postgres
// keeps fewer decimal places than Go.
func sam() auth.Account {
	return auth.Account{
		ID:           "id-sam",
		Email:        "sam@example.com",
		DisplayName:  "Sam é 🎉",
		Avatar:       "duck",
		PasswordHash: []byte{0, 1, 2, 255}, // not valid text, so it must be kept as bytes
		CreatedAt:    time.Now().Truncate(time.Second),
	}
}

// Run tests the store that newStore returns. It is called once for each test
// and must return an empty store every time.
func Run(t *testing.T, newStore func(t *testing.T) auth.Store) {
	tests := []struct {
		name string
		run  func(t *testing.T, s auth.Store)
	}{
		{"account round trip", accountRoundTrip},
		{"email taken", emailTaken},
		{"concurrent signups", concurrentSignups},
		{"changing avatar", changingAvatar},
		{"session lifetime", sessionLifetime},
		{"logging out", loggingOut},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.run(t, newStore(t)) })
	}
}

// accountRoundTrip checks that every field comes back as it went in.
func accountRoundTrip(t *testing.T, s auth.Store) {
	ctx := t.Context()
	if _, err := s.AccountByEmail(ctx, "sam@example.com"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("empty store: err = %v, want ErrNotFound", err)
	}
	want := sam()
	mustCreate(t, s, want)
	got, err := s.AccountByEmail(ctx, want.Email)
	if err != nil {
		t.Fatal(err)
	}
	expectSame(t, got, want)
}

// emailTaken checks that a refused signup leaves the first account alone.
func emailTaken(t *testing.T, s auth.Store) {
	first := sam()
	mustCreate(t, s, first)
	second := sam()
	second.ID, second.DisplayName = "id-other", "Impostor"
	if err := s.CreateAccount(t.Context(), second); !errors.Is(err, auth.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
	got, err := s.AccountByEmail(t.Context(), first.Email)
	if err != nil {
		t.Fatal(err)
	}
	expectSame(t, got, first)
}

// concurrentSignups races many signups for one email: exactly one may win.
func concurrentSignups(t *testing.T, s auth.Store) {
	const n = 20
	errs := make(chan error, n) // room for every result, so no goroutine waits
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			a := sam()
			a.ID = fmt.Sprintf("id-%d", i)
			errs <- s.CreateAccount(t.Context(), a)
		})
	}
	wg.Wait()
	close(errs)
	won := 0
	for err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, auth.ErrEmailTaken) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 {
		t.Errorf("%d signups won, want 1", won)
	}
}

// changingAvatar checks that a change is kept, and touches nothing else.
func changingAvatar(t *testing.T, s auth.Store) {
	if _, err := s.SetAvatar(t.Context(), "nobody", "cat"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("unknown account: err = %v, want ErrNotFound", err)
	}
	want, other := sam(), sam()
	other.ID, other.Email = "id-other", "other@example.com"
	mustCreate(t, s, want)
	mustCreate(t, s, other)

	want.Avatar = "cat"
	got, err := s.SetAvatar(t.Context(), want.ID, "cat")
	if err != nil {
		t.Fatal(err)
	}
	expectSame(t, got, want)
	for _, a := range []auth.Account{want, other} {
		got, err := s.AccountByEmail(t.Context(), a.Email)
		if err != nil {
			t.Fatal(err)
		}
		expectSame(t, got, a)
	}
}

// sessionLifetime checks both sides of a session's deadline, and that starting
// another session does not disturb it.
func sessionLifetime(t *testing.T, s auth.Store) {
	a := sam()
	mustCreate(t, s, a)
	h := auth.TokenHash{1}
	if _, err := s.AccountBySession(t.Context(), h, time.Now()); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("unknown session: err = %v, want ErrNotFound", err)
	}

	expires := time.Now().Add(time.Hour).Truncate(time.Second)
	mustStart(t, s, auth.Session{TokenHash: h, AccountID: a.ID, ExpiresAt: expires})
	mustStart(t, s, auth.Session{TokenHash: auth.TokenHash{2}, AccountID: a.ID, ExpiresAt: expires})

	got, err := s.AccountBySession(t.Context(), h, expires.Add(-time.Second))
	if err != nil {
		t.Fatalf("just before expiry: %v", err)
	}
	expectSame(t, got, a)
	if _, err := s.AccountBySession(t.Context(), h, expires); !errors.Is(err, auth.ErrNotFound) {
		t.Errorf("at expiry: err = %v, want ErrNotFound", err)
	}
}

// loggingOut checks that ending one session leaves the others, and that ending
// it again is harmless.
func loggingOut(t *testing.T, s auth.Store) {
	a := sam()
	mustCreate(t, s, a)
	phone, laptop := auth.TokenHash{1}, auth.TokenHash{2}
	expires := time.Now().Add(time.Hour)
	mustStart(t, s, auth.Session{TokenHash: phone, AccountID: a.ID, ExpiresAt: expires})
	mustStart(t, s, auth.Session{TokenHash: laptop, AccountID: a.ID, ExpiresAt: expires})

	for range 2 {
		if err := s.DeleteSession(t.Context(), phone); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AccountBySession(t.Context(), phone, time.Now()); !errors.Is(err, auth.ErrNotFound) {
		t.Errorf("ended session: err = %v, want ErrNotFound", err)
	}
	if _, err := s.AccountBySession(t.Context(), laptop, time.Now()); err != nil {
		t.Errorf("other session: %v", err)
	}
}

// mustCreate saves an account or fails the test.
func mustCreate(t *testing.T, s auth.Store, a auth.Account) {
	t.Helper()
	if err := s.CreateAccount(context.Background(), a); err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
}

// mustStart saves a session or fails the test.
func mustStart(t *testing.T, s auth.Store, sess auth.Session) {
	t.Helper()
	if err := s.CreateSession(context.Background(), sess); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
}

// expectSame compares accounts field by field. Times need Equal, because ==
// also compares their time zones.
func expectSame(t *testing.T, got, want auth.Account) {
	t.Helper()
	if got.ID != want.ID || got.Email != want.Email || got.DisplayName != want.DisplayName || got.Avatar != want.Avatar ||
		!bytes.Equal(got.PasswordHash, want.PasswordHash) || !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
