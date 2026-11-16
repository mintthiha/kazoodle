package shirts

import (
	"fmt"

	"github.com/mintthiha/party-games/server/internal/game"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole match the moment any phone left.
//
// The match carries on unless fewer than minToContinue remain, in which case it
// goes straight to the final screen. Otherwise the player simply stops being
// waited on. Everything they made stays: their drawings and slogans are still
// dealt, their shirt still battles, and a vote they cast still counts.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks. Leave is called only once the seat is given up.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("shirts: unexpected state type %T", current)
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
	case phaseDraw, phaseSlogans, phaseDesign:
		return next, []game.Effect{game.Send{Msg: phaseProgress(next)}, keepOrSettle(next)}, nil
	case phaseBattle:
		return next, []game.Effect{game.Send{Msg: voteProgress(next)}, keepOrSettle(next)}, nil
	default:
		// Intros, the gallery and results wait on nobody.
		return next, []game.Effect{game.KeepTimer{}}, nil
	}
}
