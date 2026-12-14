// Package authhttp is the HTTP face of package auth: signing up, logging in and
// out, and asking who is logged in. It translates between requests, cookies and
// the generated wire types, and leaves every decision to auth.Service.
//
// The session token lives in an HttpOnly cookie, which page scripts cannot
// read, so a script injected into the page cannot steal a login.
package authhttp
