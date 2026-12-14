package authhttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/protocol"
)

const (
	webOrigin = "http://localhost:5173"
	signUpOK  = `{"email":"sam@example.com","password":"correct horse","displayName":"Sam"}`
)

// newTestHandler returns the endpoints over an empty store.
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	svc, err := auth.NewService(auth.NewMemStore())
	if err != nil {
		t.Fatal(err)
	}
	return Handler(svc, []string{"localhost:5173"}, true)
}

// do sends one request as the web client would, with an optional cookie.
func do(h http.Handler, method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Origin", webOrigin)
	r.Header.Set("Content-Type", "application/json")
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// sessionCookie returns the session cookie a response set, or fails the test.
func sessionCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	t.Fatalf("no %s cookie in response %d %s", cookieName, w.Code, w.Body)
	return nil
}

// emailIn returns the email in a CurrentAccount reply, empty for a guest.
func emailIn(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var got protocol.CurrentAccount
	if err := protojson.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("reply %q: %v", w.Body, err)
	}
	return got.GetAccount().GetEmail()
}

// TestAccountLifecycle walks one browser from guest to account and back.
func TestAccountLifecycle(t *testing.T) {
	h := newTestHandler(t)

	if w := do(h, "GET", "/auth/me", "", nil); w.Code != 200 || emailIn(t, w) != "" {
		t.Fatalf("guest: %d %s", w.Code, w.Body)
	}

	w := do(h, "POST", "/auth/signup", signUpOK, nil)
	if w.Code != http.StatusCreated || emailIn(t, w) != "sam@example.com" {
		t.Fatalf("signup: %d %s", w.Code, w.Body)
	}
	c := sessionCookie(t, w)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie is missing a protection: %+v", c)
	}
	if strings.Contains(w.Body.String(), c.Value) {
		t.Error("the token is in the body, where page scripts can read it")
	}
	if w := do(h, "GET", "/auth/me", "", c); emailIn(t, w) != "sam@example.com" {
		t.Errorf("me after signup: %s", w.Body)
	}

	w = do(h, "POST", "/auth/logout", "", c)
	if w.Code != http.StatusNoContent || sessionCookie(t, w).MaxAge >= 0 {
		t.Errorf("logout: %d, cookie not cleared", w.Code)
	}
	if w := do(h, "GET", "/auth/me", "", c); emailIn(t, w) != "" {
		t.Errorf("the old cookie still works after logout: %s", w.Body)
	}

	w = do(h, "POST", "/auth/login", signUpOK, nil)
	if w.Code != http.StatusOK || emailIn(t, w) != "sam@example.com" {
		t.Errorf("login: %d %s", w.Code, w.Body)
	}
}

// TestSetAvatar checks who may change an avatar, to what, and that it lasts.
func TestSetAvatar(t *testing.T) {
	h := newTestHandler(t)
	c := sessionCookie(t, do(h, "POST", "/auth/signup", signUpOK, nil))
	tests := []struct {
		name, avatar string
		cookie       *http.Cookie
		wantStatus   int
		wantBody     string
	}{
		{"guest", "duck", nil, 401, "not_logged_in"},
		{"dead session", "duck", &http.Cookie{Name: cookieName, Value: "gone"}, 401, "not_logged_in"},
		{"nothing picked", "", c, 400, "invalid_avatar"},
		{"not a name", "../duck", c, 400, "invalid_avatar"},
		{"too long", strings.Repeat("a", 25), c, 400, "invalid_avatar"},
		{"picked", "duck", c, 200, `"duck"`},
		{"changed", "cat", c, 200, `"cat"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(h, "POST", "/auth/avatar", `{"avatar":"`+tt.avatar+`"}`, tt.cookie)
			if w.Code != tt.wantStatus || !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
	if w := do(h, "GET", "/auth/me", "", c); !strings.Contains(w.Body.String(), `"cat"`) {
		t.Errorf("me after changing: %s", w.Body)
	}
}

// TestErrors checks the status and code the client sees for each failure.
func TestErrors(t *testing.T) {
	tests := []struct {
		name, path, body string
		wantStatus       int
		wantCode         string
	}{
		{"not json", "/auth/signup", "hello", 400, "bad_request"},
		{"body too big", "/auth/signup", `{"email":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 400, "bad_request"},
		{"bad email", "/auth/signup", `{"email":"sam","password":"correct horse"}`, 400, "invalid_email"},
		{"short password", "/auth/signup", `{"email":"a@b.co","password":"x"}`, 400, "password_too_short"},
		{"long password", "/auth/signup", `{"email":"a@b.co","password":"` + strings.Repeat("a", 73) + `"}`, 400, "password_too_long"},
		{"email taken", "/auth/signup", signUpOK, 409, "email_taken"},
		{"wrong password", "/auth/login", `{"email":"sam@example.com","password":"wrong horse"}`, 401, "invalid_credentials"},
	}
	h := newTestHandler(t)
	do(h, "POST", "/auth/signup", signUpOK, nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(h, "POST", tt.path, tt.body, nil)
			var got protocol.ErrorInfo
			if err := protojson.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != tt.wantStatus || got.GetCode() != tt.wantCode {
				t.Errorf("got %d %q, want %d %q", w.Code, got.GetCode(), tt.wantStatus, tt.wantCode)
			}
		})
	}
}

// TestRejectsFormPost covers the one kind of POST another site can send without
// the browser asking permission first.
func TestRejectsFormPost(t *testing.T) {
	r := httptest.NewRequest("POST", "/auth/login", strings.NewReader(signUpOK))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(w, r)
	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("status = %d, want 415", w.Code)
	}
}

// TestCORS checks who may call, for real requests and for preflights.
func TestCORS(t *testing.T) {
	tests := []struct {
		name, method, origin string
		wantStatus           int
		wantAllow            string
	}{
		{"web client", "GET", webOrigin, 200, webOrigin},
		{"web client preflight", "OPTIONS", webOrigin, 204, webOrigin},
		{"no origin", "GET", "", 200, ""},
		{"same host", "GET", "http://example.com", 200, "http://example.com"},
		{"other site", "GET", "https://evil.test", 403, ""},
		{"other site preflight", "OPTIONS", "https://evil.test", 403, ""},
		{"lookalike host", "GET", "http://localhost:5173.evil.test", 403, ""},
		{"opaque origin", "GET", "null", 403, ""},
	}
	h := newTestHandler(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/auth/me", nil) // its Host is example.com
			if tt.origin != "" {
				r.Header.Set("Origin", tt.origin)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if got := w.Header().Get("Access-Control-Allow-Origin"); w.Code != tt.wantStatus || got != tt.wantAllow {
				t.Errorf("got %d, allow %q; want %d, %q", w.Code, got, tt.wantStatus, tt.wantAllow)
			}
		})
	}
}

// TestOriginPatterns covers the pattern forms PG_ALLOWED_ORIGINS accepts.
func TestOriginPatterns(t *testing.T) {
	tests := []struct {
		pattern, origin string
		want            bool
	}{
		{"*.example.org", "https://play.example.org", true},
		{"*.example.org", "https://example.org", false},
		{"https://play.example.org", "https://play.example.org", true},
		{"https://play.example.org", "http://play.example.org", false},
		{"PLAY.example.org", "https://play.EXAMPLE.org", true},
		{"[", "https://play.example.org", false},
	}
	for _, tt := range tests {
		if got := originAllowed(tt.origin, "api.test", []string{tt.pattern}); got != tt.want {
			t.Errorf("originAllowed(%q, pattern %q) = %v, want %v", tt.origin, tt.pattern, got, tt.want)
		}
	}
}
