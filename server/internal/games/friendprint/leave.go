package friendprint

import (
	"fmt"

	"github.com/mintthiha/party-games/server/internal/game"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole match the moment any phone left.
//
// The match carries on unless fewer than minToContinue remain, in which case
// it goes straight to the final screen. Otherwise the player simply stops
// being waited on. The round they left keeps its shape: the same roles, and
// they can still be named on a ballot and still be given a role, because
// changing the number of roles under ballots already being filled in would
// spoil those. A ballot they locked still counts; one they never locked is
// dropped when the matching closes. The next round is dealt without them.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks, so a sleeping phone can never stall a round, and what it had saved
// is still there when it comes back. Leave is called only once the seat is
// given up, or the host removes the player.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("friendprint: unexpected state type %T", current)
	}
	// Every return below that does not change phase says KeepTimer (directly
	// or inside keepOrSettle): the room cancels its clock after any effects
	// that do not, and a departure must not freeze the match.
	if !st.isPresent(playerID) || st.phase == phaseFinal {
		return st, []game.Effect{game.KeepTimer{}}, nil
	}

	next := st.clone()
	next.present = without(st.present, playerID)
	if len(next.present) < minToContinue {
		return endEarly(next)
	}

	switch st.phase {
	case phaseTheme, phaseAssign, phaseDefence, phaseTieVote:
		return next, []game.Effect{game.Send{Msg: progress(next)}, keepOrSettle(next)}, nil
	default:
		// The phases that only show something wait on nobody.
		return next, []game.Effect{game.KeepTimer{}}, nil
	}
}
