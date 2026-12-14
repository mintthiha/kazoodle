package auth_test

import (
	"testing"

	"github.com/mintthiha/party-games/server/internal/auth"
	"github.com/mintthiha/party-games/server/internal/auth/storetest"
)

// TestMemStore holds the in-memory store to the same promises as the database.
// It is in package auth_test because storetest imports auth, and Go does not
// allow two packages to import each other.
func TestMemStore(t *testing.T) {
	storetest.Run(t, func(*testing.T) auth.Store { return auth.NewMemStore() })
}
