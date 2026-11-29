package encore

import (
	"testing"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

func leave(t *testing.T, g *Game, st *state, id string) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Leave(st, id)
	if err != nil {
		t.Fatalf("Leave: %v", err)
	}
	return next.(*state), effects
}

// TestLeavingMidWrite: the leaver stops being waited on, and an answer they
// already wrote stays in the round.
func TestLeavingMidWrite(t *testing.T) {
	g, st := begin(t, 5)
	st, _ = expire(t, g, st) // → write
	st, _ = act(t, g, st, "p4", answerMsg("written before leaving"))
	st, _ = act(t, g, st, "p1", answerMsg("one"))
	st, _ = act(t, g, st, "p2", answerMsg("two"))
	st, _ = act(t, g, st, "p5", answerMsg("five"))
	st, effects := leave(t, g, st, "p3")
	pg := sent(effects, "")[0].GetProgress()
	if len(pg.GetPlayers()) != 4 {
		t.Errorf("still waiting on %v", pg.GetPlayers())
	}
	// Everyone left is done, so the phase settles.
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("clock %v", tm)
	}
	st, _ = leave(t, g, st, "p4")
	st, _ = expire(t, g, st) // → answers
	if len(st.answers) != 4 || answerOf(t, st, "p4") == "" {
		t.Errorf("answers %v", st.answers)
	}
	for _, a := range st.answers {
		if a.author == "p3" {
			t.Error("a leaver who wrote nothing has an answer")
		}
	}
}

func TestTooFewPlayersEndsTheSeason(t *testing.T) {
	g, st := begin(t, 4)
	// Down to three, the season carries on.
	st, effects := leave(t, g, st, "p3")
	if st.phase != phaseIntro {
		t.Fatalf("with three left: %s", st.phase)
	}
	st, effects = leave(t, g, st, "p2")
	fr := sent(effects, "")[0].GetFinalResult()
	if st.phase != phaseFinal || !fr.GetEndedEarly() || len(fr.GetStandings()) != 2 {
		t.Errorf("%s, %v", st.phase, fr)
	}
	// A second departure from the final screen changes nothing.
	next, effects := leave(t, g, st, "p1")
	if next != st {
		t.Error("leaving the final screen changed it")
	}
	if _, kept := clock(effects); !kept {
		t.Error("no KeepTimer")
	}
}

// TestTheEliminatedLeaving: nobody is left to come back, so the goodbye and
// re-entry are skipped.
func TestTheEliminatedLeaving(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = playChallenge(t, g, st, nil, nil)
	st, _ = toElimVote(t, g, st)
	st, _ = elimVotes(t, g, st, map[string]string{"p1": "p4", "p2": "p4", "p3": "p4", "p4": "p1"})
	st, _ = expire(t, g, st) // → goodbye
	if st.phase != phaseGoodbye {
		t.Fatalf("at %s", st.phase)
	}
	st, effects := leave(t, g, st, "p4")
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("clock %v: nobody left to wait on", tm)
	}
	st, _ = expire(t, g, st)
	if st.phase != phaseIntro || st.round != 1 || len(st.players) != 3 {
		t.Errorf("after the goodbye: %s round %d with %v", st.phase, st.round+1, st.players)
	}
}

// TestAHolderLeaving: the advantage goes with them.
func TestAHolderLeaving(t *testing.T) {
	g, st := withAdvantage(t, pb.Advantage_ADVANTAGE_BODYGUARD)
	st, effects := leave(t, g, st, "p1")
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("clock %v: the only holder left", tm)
	}
	st, effects = expire(t, g, st)
	ev := sent(effects, "")[0].GetEliminationVotePhase()
	if st.phase != phaseElimVote || len(ev.GetPlays()) != 0 || len(ev.GetCandidateIds()) != 3 {
		t.Errorf("%s, %v", st.phase, ev)
	}
}
