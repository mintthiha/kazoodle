package authhttp

import (
	"errors"
	"log"
	"net/http"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/protocol"
)

// cookieName is the cookie holding the session token.
const cookieName = "pg_session"

// handler serves the /auth/ endpoints.
type handler struct {
	svc          *auth.Service
	secureCookie bool
}

// Handler returns the /auth/ endpoints.
//
// allowedOrigins is the same list ws.Handler takes: the sites whose pages may
// call this server from a browser. secureCookie restricts the session cookie to
// HTTPS (and localhost); turn it off only to develop over plain HTTP.
func Handler(svc *auth.Service, allowedOrigins []string, secureCookie bool) http.Handler {
	h := &handler{svc: svc, secureCookie: secureCookie}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/signup", h.signUp)
	mux.HandleFunc("POST /auth/login", h.logIn)
	mux.HandleFunc("POST /auth/logout", h.logOut)
	mux.HandleFunc("POST /auth/avatar", h.setAvatar)
	mux.HandleFunc("GET /auth/me", h.me)
	return withCORS(allowedOrigins, mux)
}

// signUp creates an account and logs the browser in to it.
func (h *handler) signUp(w http.ResponseWriter, r *http.Request) {
	var req protocol.SignUp
	if !readJSON(w, r, &req) {
		return
	}
	a, token, err := h.svc.SignUp(r.Context(), req.GetEmail(), req.GetPassword(), req.GetDisplayName())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setCookie(w, token)
	writeJSON(w, http.StatusCreated, currentAccount(a))
}

// logIn logs the browser in to an existing account.
func (h *handler) logIn(w http.ResponseWriter, r *http.Request) {
	var req protocol.LogIn
	if !readJSON(w, r, &req) {
		return
	}
	a, token, err := h.svc.LogIn(r.Context(), req.GetEmail(), req.GetPassword())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setCookie(w, token)
	writeJSON(w, http.StatusOK, currentAccount(a))
}

// logOut ends the browser's session. Logging out as a guest succeeds too.
func (h *handler) logOut(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := h.svc.LogOut(r.Context(), c.Value); err != nil {
			writeAuthError(w, err)
			return
		}
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// me says who the browser is logged in as. A guest gets an empty
// CurrentAccount, not an error.
func (h *handler) me(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(cookieName)
	if err != nil { // the only possible error is that there is no cookie
		writeJSON(w, http.StatusOK, &protocol.CurrentAccount{})
		return
	}
	a, err := h.svc.Authenticate(r.Context(), c.Value)
	if errors.Is(err, auth.ErrNoSession) {
		h.clearCookie(w) // stop the browser sending a dead token
		writeJSON(w, http.StatusOK, &protocol.CurrentAccount{})
		return
	}
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, currentAccount(a))
}

// setAvatar changes the logged-in account's avatar.
func (h *handler) setAvatar(w http.ResponseWriter, r *http.Request) {
	var req protocol.SetAvatar
	if !readJSON(w, r, &req) {
		return
	}
	c, err := r.Cookie(cookieName)
	if err != nil { // the only possible error is that there is no cookie
		writeAuthError(w, auth.ErrNoSession)
		return
	}
	a, err := h.svc.SetAvatar(r.Context(), c.Value, req.GetAvatar())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, currentAccount(a))
}

// setCookie gives the browser its session token.
func (h *handler) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, h.cookie(token, int(auth.SessionLifetime.Seconds())))
}

// clearCookie makes the browser forget its session token.
func (h *handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, h.cookie("", -1)) // a negative MaxAge means "delete now"
}

// cookie builds the session cookie. Setting and clearing must agree on every
// attribute, or the browser treats them as two different cookies.
func (h *handler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	}
}

// currentAccount converts an account to its wire form, leaving out everything
// the browser has no business seeing.
func currentAccount(a auth.Account) *protocol.CurrentAccount {
	return &protocol.CurrentAccount{
		Account: &protocol.Account{Id: a.ID, Email: a.Email, DisplayName: a.DisplayName, Avatar: a.Avatar},
	}
}

// writeAuthError reports a failure from the auth service. Anything it does not
// recognise is our fault: the detail goes to the log, not to the client.
func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidEmail):
		writeError(w, http.StatusBadRequest, "invalid_email")
	case errors.Is(err, auth.ErrPasswordTooShort):
		writeError(w, http.StatusBadRequest, "password_too_short")
	case errors.Is(err, auth.ErrPasswordTooLong):
		writeError(w, http.StatusBadRequest, "password_too_long")
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, auth.ErrTooManyAttempts):
		writeError(w, http.StatusTooManyRequests, "too_many_attempts")
	case errors.Is(err, auth.ErrNoSession):
		writeError(w, http.StatusUnauthorized, "not_logged_in")
	case errors.Is(err, auth.ErrInvalidAvatar):
		writeError(w, http.StatusBadRequest, "invalid_avatar")
	default:
		log.Printf("auth: %v", err)
		writeError(w, http.StatusInternalServerError, "internal")
	}
}
