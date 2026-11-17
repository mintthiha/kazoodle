package friendprint

import (
	"slices"

	"github.com/mintthiha/party-games/server/internal/game"
)

// This file is the rules for one ballot, on plain values: no state, no
// messages. A ballot is a map from role id to the player given that role.

// checkBallot returns a *game.Rejected unless every entry of the ballot names
// a role of this round and a player of this round, and no player holds two
// roles. It does not ask for the ballot to be complete: a ballot is saved
// while it is being filled in. See isComplete for that.
//
// This is the check that keeps a ballot a one-to-one matching no matter what
// a client sends.
func checkBallot(ballot map[string]string, roles, cast []string) error {
	holder := make(map[string]string) // player -> the role they were given
	for roleID, playerID := range ballot {
		if !slices.Contains(roles, roleID) {
			return game.Reject(codeUnknownRole, "%q is not a role this round", roleID)
		}
		if !slices.Contains(cast, playerID) {
			return game.Reject(codeUnknownPlayer, "%q is not playing this round", playerID)
		}
		if other, taken := holder[playerID]; taken {
			return game.Reject(codeDuplicatePlayer, "%s was given both %s and %s", playerID, other, roleID)
		}
		holder[playerID] = roleID
	}
	return nil
}

// isComplete reports whether the ballot matches every role. Together with
// checkBallot, and with as many roles as players, that makes it a full
// one-to-one matching: everyone has exactly one role.
func isComplete(ballot map[string]string, roles []string) bool {
	for _, roleID := range roles {
		if ballot[roleID] == "" {
			return false
		}
	}
	return true
}
