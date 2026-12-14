package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const goodPassword = "correct horse"

// fakeClock is a clock that only moves when a test moves it.
type fakeClock struct{ t time.Time }

// now returns the fake time.
func (c *fakeClock) now() time.Time { return c.t }

// newTestService returns a service with a clock the test controls and the
// cheapest bcrypt cost, so tests are not slowed by hashing.
func newTestService(t *testing.T) (*Service, *fakeClock) {
	t.Helper()
	clk := &fakeClock{t: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	s, err := newService(NewMemStore(), clk.now, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return s, clk
}

// mustSignUp registers an account with goodPassword and returns its token.
func mustSignUp(t *testing.T, s *Service, email string) (Account, string) {
	t.Helper()
	a, token, err := s.SignUp(context.Background(), email, goodPassword, "Sam")
	if err != nil {
		t.Fatalf("SignUp(%q): %v", email, err)
	}
	return a, token
}

// TestSignUpValidation covers each rule and its boundaries.
func TestSignUpValidation(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"ok", "sam@example.com", goodPassword, nil},
		{"shortest password", "sam@example.com", strings.Repeat("a", 8), nil},
		{"longest password", "sam@example.com", strings.Repeat("a", 72), nil},
		{"short counts characters not bytes", "sam@example.com", strings.Repeat("é", 7), ErrPasswordTooShort},
		{"long counts bytes not characters", "sam@example.com", strings.Repeat("é", 37), ErrPasswordTooLong},
		{"password too short", "sam@example.com", strings.Repeat("a", 7), ErrPasswordTooShort},
		{"password too long", "sam@example.com", strings.Repeat("a", 73), ErrPasswordTooLong},
		{"empty email", "", goodPassword, ErrInvalidEmail},
		{"no at sign", "sam", goodPassword, ErrInvalidEmail},
		{"name and address", "Sam <sam@example.com>", goodPassword, ErrInvalidEmail},
		{"email too long", strings.Repeat("a", 250) + "@example.com", goodPassword, ErrInvalidEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestService(t)
			_, token, err := s.SignUp(context.Background(), tt.email, tt.password, "")
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if (token != "") != (tt.want == nil) {
				t.Errorf("token = %q with err %v", token, err)
			}
		})
	}
}

// TestSignUpStoresCleanAccount checks what is kept, the password above all.
func TestSignUpStoresCleanAccount(t *testing.T) {
	s, _ := newTestService(t)
	a, _, err := s.SignUp(context.Background(), " Sam@Example.COM ", goodPassword, "  Sam \n  the  "+strings.Repeat("x", 40))
	if err != nil {
		t.Fatal(err)
	}
	if a.Email != "sam@example.com" {
		t.Errorf("Email = %q", a.Email)
	}
	if want := "Sam the " + strings.Repeat("x", 16); a.DisplayName != want {
		t.Errorf("DisplayName = %q, want %q", a.DisplayName, want)
	}
	if strings.Contains(string(a.PasswordHash), goodPassword) {
		t.Error("password stored in the clear")
	}
}

// TestSignUpEmailTaken treats differently typed versions of one address as one.
func TestSignUpEmailTaken(t *testing.T) {
	s, _ := newTestService(t)
	mustSignUp(t, s, "sam@example.com")
	_, _, err := s.SignUp(context.Background(), "SAM@example.com", goodPassword, "")
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

// TestSignUpConcurrent races signups for one email: exactly one may win.
func TestSignUpConcurrent(t *testing.T) {
	s, _ := newTestService(t)
	const n = 20
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			_, _, err := s.SignUp(context.Background(), "sam@example.com", goodPassword, "")
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	won := 0
	for err := range errs {
		if err == nil {
			won++
		} else if !errors.Is(err, ErrEmailTaken) {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if won != 1 {
		t.Errorf("%d signups succeeded, want 1", won)
	}
}

// TestLogIn checks that every kind of failure looks the same from outside.
func TestLogIn(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		want     error
	}{
		{"ok", "sam@example.com", goodPassword, nil},
		{"email typed differently", " SAM@example.com", goodPassword, nil},
		{"wrong password", "sam@example.com", "wrong horse", ErrInvalidCredentials},
		{"empty password", "sam@example.com", "", ErrInvalidCredentials},
		{"unknown email", "alex@example.com", goodPassword, ErrInvalidCredentials},
		{"malformed email", "nope", goodPassword, ErrInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestService(t)
			want, _ := mustSignUp(t, s, "sam@example.com")
			got, token, err := s.LogIn(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				return
			}
			if got.ID != want.ID {
				t.Errorf("logged in as %q, want %q", got.ID, want.ID)
			}
			if who, err := s.Authenticate(context.Background(), token); err != nil || who.ID != want.ID {
				t.Errorf("Authenticate = %q, %v", who.ID, err)
			}
		})
	}
}

// TestLogInThrottle blocks after maxAttempts, for that email only, and lifts
// when the window has passed.
func TestLogInThrottle(t *testing.T) {
	ctx := context.Background()
	s, clk := newTestService(t)
	mustSignUp(t, s, "sam@example.com")
	mustSignUp(t, s, "alex@example.com")

	for i := range maxAttempts {
		if _, _, err := s.LogIn(ctx, "sam@example.com", "wrong horse"); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: err = %v", i+1, err)
		}
	}
	if _, _, err := s.LogIn(ctx, "sam@example.com", goodPassword); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("err = %v, want ErrTooManyAttempts", err)
	}
	if _, _, err := s.LogIn(ctx, "alex@example.com", goodPassword); err != nil {
		t.Errorf("another account was blocked too: %v", err)
	}

	clk.t = clk.t.Add(attemptWindow)
	if _, _, err := s.LogIn(ctx, "sam@example.com", goodPassword); err != nil {
		t.Errorf("still blocked after the window: %v", err)
	}
}

// TestLogInSuccessResetsThrottle means logging in often is never punished.
func TestLogInSuccessResetsThrottle(t *testing.T) {
	s, _ := newTestService(t)
	mustSignUp(t, s, "sam@example.com")
	for i := range maxAttempts + 1 {
		if _, _, err := s.LogIn(context.Background(), "sam@example.com", goodPassword); err != nil {
			t.Fatalf("login %d: %v", i+1, err)
		}
	}
}

// TestThrottleSweep checks that abandoned entries do not pile up.
func TestThrottleSweep(t *testing.T) {
	th := newThrottle()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	th.allow("old@example.com", start)
	th.allow("new@example.com", start.Add(attemptWindow))
	if _, kept := th.attempts["old@example.com"]; kept {
		t.Error("expired entry was not swept")
	}
}

// TestSessionExpiry checks both sides of the deadline.
func TestSessionExpiry(t *testing.T) {
	ctx := context.Background()
	s, clk := newTestService(t)
	_, token := mustSignUp(t, s, "sam@example.com")

	clk.t = clk.t.Add(SessionLifetime - time.Second)
	if _, err := s.Authenticate(ctx, token); err != nil {
		t.Fatalf("just before expiry: %v", err)
	}
	clk.t = clk.t.Add(time.Second)
	if _, err := s.Authenticate(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatalf("at expiry: err = %v, want ErrNoSession", err)
	}
}

// TestLogOut ends one session and leaves the account's others alone.
func TestLogOut(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestService(t)
	_, phone := mustSignUp(t, s, "sam@example.com")
	_, laptop, err := s.LogIn(ctx, "sam@example.com", goodPassword)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // twice, because a repeat must be harmless
		if err := s.LogOut(ctx, phone); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Authenticate(ctx, phone); !errors.Is(err, ErrNoSession) {
		t.Errorf("logged-out session: err = %v, want ErrNoSession", err)
	}
	if _, err := s.Authenticate(ctx, laptop); err != nil {
		t.Errorf("other session: %v", err)
	}
}
