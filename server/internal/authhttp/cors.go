package authhttp

import (
	"net/http"
	"net/url"
	"path"
	"strings"
)

// withCORS lets pages from the allowed origins call next and read its replies,
// and refuses browser requests from anywhere else. The web client needs it
// because it is served from a different port to this server.
//
// Refusing matters as much as allowing. The browser attaches the session cookie
// by itself, so without the check another site could act as whoever is logged
// in. A request with no Origin header did not come from a page on another site,
// so it goes through.
func withCORS(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The reply depends on Origin, so a cache must not reuse it for another.
		w.Header().Add("Vary", "Origin")

		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		if !originAllowed(origin, r.Host, allowed) {
			writeError(w, http.StatusForbidden, "origin_not_allowed")
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// A preflight: the browser asking permission before the real request.
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// originAllowed reports whether an Origin header is this server itself or
// matches one of the patterns. The rules are those coder/websocket applies to
// the same list, so one setting means the same thing in both places: a pattern
// is a host such as "localhost:5173", may contain "*", and may begin with a
// scheme to require it.
func originAllowed(origin, host string, patterns []string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, host) {
		return true
	}
	for _, p := range patterns {
		target := u.Host
		if strings.Contains(p, "://") {
			target = u.Scheme + "://" + u.Host
		}
		// A malformed pattern matches nothing, which is the safe way to fail.
		if ok, err := path.Match(strings.ToLower(p), strings.ToLower(target)); err == nil && ok {
			return true
		}
	}
	return false
}
