// Package auth owns accounts and login sessions: creating an account, checking
// a password, and working out which account a session token belongs to.
//
// It knows nothing about HTTP (see package authhttp) or about rooms and games.
// Having an account is optional; guests never touch this package. Where
// accounts are kept is behind the Store interface, so the rules here are the
// same whether that is a map in memory or a database.
package auth
