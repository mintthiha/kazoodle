package meltdown

import (
	"fmt"

	"github.com/mintthiha/party-games/server/internal/game"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole match the moment any phone left.
//
// The match carries on unless fewer than minToContinue remain, in which case
// it goes straight to the final screen. Otherwise the player simply stops
// being waited on. What they already made stays: a twist they sent is still a
// post, a vote they cast still counts. Their answer, if it had not been handed
// out yet, is dropped at the shuffle.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks, so a sleeping phone can never stall a round. Leave is called only
// once the seat is given up.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("meltdown: unexpected state type %T", current)
	}
	// Every return below that does not change phase says KeepTimer (inside
	// keepOrSettle): the room cancels its clock after any effects that do
	// not, and a departure must not freeze the match.
	if !st.isPresent(playerID) || st.phase == phaseFinal {
		return st, []game.Effect{game.KeepTimer{}}, nil
	}

	next := st.clone()
	next.present = without(st.present, playerID)
	if len(next.present) < minToContinue {
		return endEarly(next)
	}

	switch st.phase {
	case phaseAnswer, phasePick, phaseTwist:
		return next, []game.Effect{game.Send{Msg: phaseProgress(next)}, keepOrSettle(next)}, nil
	case phaseVote:
		return next, []game.Effect{game.Send{Msg: voteProgress(next)}, keepOrSettle(next)}, nil
	default:
		// Intros, the shuffle, results and standings wait on nobody.
		return next, []game.Effect{game.KeepTimer{}}, nil
	}
}
