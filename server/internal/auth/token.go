package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

// TokenHash is the SHA-256 of a session token. It is an array rather than a
// slice, so it can be compared with == and used as a map key.
type TokenHash [sha256.Size]byte

// newToken returns a fresh, unguessable session token.
func newToken() string {
	return rand.Text()
}

// hashToken returns the form of a token that is safe to store. Anyone who reads
// a stolen copy of the database gets hashes, which cannot be used to log in.
//
// A fast hash is right here and wrong for passwords: a token is long and
// random, so it cannot be guessed, however quickly someone can try.
func hashToken(token string) TokenHash {
	return sha256.Sum256([]byte(token))
}
