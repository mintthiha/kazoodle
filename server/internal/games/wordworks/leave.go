package wordworks

import (
	"fmt"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole match the moment any phone left.
//
// The match carries on unless fewer than minToContinue remain, in which case
// it goes straight to the final screen. Otherwise the player simply stops
// being waited on, and nothing they did is undone: their warm-up words stay in
// other people's pools (and keep earning them points), an answer they
// submitted stays on the ballot, a vote they cast still counts, and their
// score stays on the leaderboard, marked as gone.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks, so a sleeping phone can never stall a round. Leave is called only
// once the seat is given up.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("wordworks: unexpected state type %T", current)
	}
	// Every return below that does not change phase says KeepTimer (inside
	// keepOrSettle): the room cancels its clock after any effects that do
	// not, and a departure must not freeze the match.
	if !st.isPresent(playerID) || st.phase == phaseFinal {
		return st, []game.Effect{game.KeepTimer{}}, nil
	}

	next := st.clone()
	// A departure arrives with no time on it, and the time in the state is
	// the last event's, by now out of date. Zero says "unknown", so a clock
	// armed below makes no claim about when it runs out (see state.remaining).
	next.now = time.Time{}
	next.present = without(st.present, playerID)
	if len(next.present) < minToContinue {
		return endEarly(next)
	}

	switch st.phase {
	case phaseWarmup, phaseAnswer:
		return next, []game.Effect{game.Send{Msg: phaseProgress(next)}, keepOrSettle(next)}, nil
	case phaseVote:
		return next, []game.Effect{game.Send{Msg: voteProgress(next)}, keepOrSettle(next)}, nil
	default:
		// Intros, the pool beat, results and standings wait on nobody.
		return next, []game.Effect{game.KeepTimer{}}, nil
	}
}
