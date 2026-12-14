package postgres

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/auth/storetest"
)

// newDatabase creates an empty database for one test and returns its URL. It is
// dropped when the test ends, so tests never see each other's rows, or yours.
//
// It needs PG_TEST_DATABASE_URL to name a server it may create databases on. CI
// always sets that; without it, on a machine with no database, the test skips.
func newDatabase(t *testing.T) string {
	t.Helper()
	server := os.Getenv("PG_TEST_DATABASE_URL")
	if server == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("PG_TEST_DATABASE_URL must be set in CI")
		}
		t.Skip("PG_TEST_DATABASE_URL is not set; see server/README.md")
	}
	u, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgx.Connect(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context() is already cancelled by the time cleanup runs.
		ctx := context.Background()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("dropping %s: %v", name, err)
		}
		admin.Close(ctx)
	})
	u.Path = "/" + name
	return u.String()
}

// mustOpen opens a database until the end of the test.
func mustOpen(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()
	pool, err := Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestAccountStore holds the database to the same promises as the in-memory
// store.
func TestAccountStore(t *testing.T) {
	storetest.Run(t, func(t *testing.T) auth.Store {
		return NewAccountStore(mustOpen(t, newDatabase(t)))
	})
}

// TestSurvivesRestart is the reason for having a database at all.
func TestSurvivesRestart(t *testing.T) {
	url := newDatabase(t)
	signUp := func() string {
		pool := mustOpen(t, url)
		defer pool.Close()
		svc, err := auth.NewService(NewAccountStore(pool))
		if err != nil {
			t.Fatal(err)
		}
		_, token, err := svc.SignUp(t.Context(), "sam@example.com", "correct horse", "Sam")
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	token := signUp()

	svc, err := auth.NewService(NewAccountStore(mustOpen(t, url)))
	if err != nil {
		t.Fatal(err)
	}
	if a, err := svc.Authenticate(t.Context(), token); err != nil || a.DisplayName != "Sam" {
		t.Errorf("session after a restart: %q, %v", a.DisplayName, err)
	}
	if _, _, err := svc.LogIn(t.Context(), "sam@example.com", "correct horse"); err != nil {
		t.Errorf("login after a restart: %v", err)
	}
}

// TestOpenTogether starts several servers on one empty database at once.
func TestOpenTogether(t *testing.T) {
	url := newDatabase(t)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			pool, err := Open(t.Context(), url)
			if err != nil {
				t.Errorf("Open: %v", err)
				return
			}
			pool.Close()
		})
	}
	wg.Wait()
}

// TestCreateSessionClearsExpired checks that an account's dead sessions go and
// its live ones stay.
func TestCreateSessionClearsExpired(t *testing.T) {
	pool := mustOpen(t, newDatabase(t))
	s := NewAccountStore(pool)
	if err := s.CreateAccount(t.Context(), auth.Account{ID: "a", Email: "a@example.com", PasswordHash: []byte("x"), CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for i, life := range []time.Duration{-time.Hour, time.Hour, time.Hour} {
		err := s.CreateSession(t.Context(), auth.Session{
			TokenHash: auth.TokenHash{byte(i)}, AccountID: "a", ExpiresAt: time.Now().Add(life),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM sessions").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("%d sessions left, want the 2 live ones", n)
	}
}

// TestOpenUnreachable checks that a missing database is reported, and without
// its password.
func TestOpenUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Port 1 is never a database, so this is refused at once.
	_, err := Open(ctx, "postgres://pg:hunter2@127.0.0.1:1/party_games")
	if err == nil {
		t.Fatal("Open succeeded with no database")
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("the password is in the error: %v", err)
	}
}
