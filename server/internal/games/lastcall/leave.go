package lastcall

import (
	"fmt"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// Leave applies one player's departure, implementing game.Leaver. Without it
// the room would end the whole match the moment any phone left.
//
// The match carries on unless fewer than minToContinue remain. The player
// stops being waited on and can no longer die or win, but their line stays on
// the leaderboard, marked as gone, and what they already did stands: a glass
// they poisoned is still poisoned, a vote they cast still counts. If they had
// the body in the Escape, the ghost furthest along gets it.
//
// A player whose phone has only dropped has not left. The room holds their
// seat for a while; the game does not hear about it and keeps running on its
// clocks, so a sleeping phone can never stall a match. Leave is called only
// once the seat is given up.
func (g *Game) Leave(current game.State, playerID string) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		return current, nil, fmt.Errorf("lastcall: unexpected state type %T", current)
	}
	// Every return below that does not change phase says KeepTimer (inside
	// keepOrSettle): the room cancels its clock after any effects that do
	// not, and a departure must not freeze the match.
	if !st.isPresent(playerID) || st.phase == phaseOver {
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

	next.atRisk = without(st.atRisk, playerID)
	if next.floor != nil {
		next.floor.risk = without(next.floor.risk, playerID)
	}
	if next.run != nil {
		next.run.leave(playerID, next.present, next.ahead)
		next.syncBodies()
		if next.ending == pb.Ending_ENDING_UNSPECIFIED {
			next.winner, next.ending = next.run.verdict(next.present, next.ahead)
			if next.ending != pb.Ending_ENDING_UNSPECIFIED {
				// Only one runner is left: there is no race to finish.
				next.paused = false
				next.phase = phaseOver
				return next, enter(next), nil
			}
		} else if next.winner == playerID {
			// They won and left during the turn's results. Whoever was next
			// wins, or, if nobody else has, the race goes on.
			next.winner, next.ending = next.run.verdict(next.present, next.ahead)
		}
	}
	if len(next.actors()) == 0 && !next.allDone() {
		return next, []game.Effect{game.KeepTimer{}}, nil // a phase that waits on nobody
	}
	return next, []game.Effect{game.Send{Msg: progress(next)}, keepOrSettle(next)}, nil
}
