package encore

import (
	"fmt"

	"github.com/mintthiha/party-games/server/internal/game"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole season the moment any phone left.
//
// The season carries on unless fewer than minToContinue remain, in which case
// it goes straight to the final scores. Otherwise the player stops being
// waited on and stops being someone you can vote for. An answer they already
// wrote stays in the round and can still win votes; an advantage they held
// is lost; if they were the one voted out, the goodbye and re-entry are
// skipped, since there is nobody to come back.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks, so a sleeping phone can never stall a round, and their answer,
// vote and score are all still there when it comes back. Leave is called
// only once the seat is given up, or the host removes the player.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("encore: unexpected state type %T", current)
	}
	// Every return below that does not change phase says KeepTimer (directly
	// or inside keepOrSettle): the room cancels its clock after any effects
	// that do not, and a departure must not freeze the season.
	if !st.isPresent(playerID) || st.phase == phaseFinal {
		return st, []game.Effect{game.KeepTimer{}}, nil
	}

	next := st.clone()
	next.present = without(st.present, playerID)
	delete(next.holders, playerID)
	if len(next.present) < minToContinue {
		return endEarly(next)
	}

	switch st.phase {
	case phaseCasting, phaseWrite, phaseVote, phaseAdvantage, phaseElimVote, phaseGoodbye, phaseFinaleVote:
		return next, []game.Effect{game.Send{Msg: progress(next)}, keepOrSettle(next)}, nil
	default:
		// The phases that only show something wait on nobody.
		return next, []game.Effect{game.KeepTimer{}}, nil
	}
}
