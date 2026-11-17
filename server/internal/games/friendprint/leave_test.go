package friendprint

import (
	"slices"
	"testing"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// leave has a player give up their seat and fails the test on an error.
func leave(t *testing.T, g *Game, st *state, playerID string) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Leave(st, playerID)
	if err != nil {
		t.Fatalf("Leave(%s): %v", playerID, err)
	}
	return next.(*state), effects
}

// TestLeavingMidBallot: the round keeps its shape. A locked ballot still
// counts, an abandoned draft does not, and both leavers can still be named.
func TestLeavingMidBallot(t *testing.T) {
	g, st := start(t, 5, "")
	st = toAssign(t, g, st)
	first := st.roles[0]

	// p4 locks a full ballot and leaves; p5 saves half of one and leaves.
	st, _ = act(t, g, st, "p4", saveMsg(rotated(st, 0)))
	st, _ = act(t, g, st, "p4", lockMsg)
	st, _ = act(t, g, st, "p5", saveMsg(map[string]string{first: "p5"}))
	st, effects := leave(t, g, st, "p4")
	if _, kept := clock(effects); !kept {
		t.Error("a departure stopped the phase clock")
	}
	st, effects = leave(t, g, st, "p5")
	if pg := msgs(effects, "")[0].GetProgress().GetPlayers(); len(pg) != 3 {
		t.Errorf("progress still waits on %d players, want 3", len(pg))
	}
	if len(st.roles) != 5 || len(st.cast) != 5 {
		t.Fatalf("the round changed shape: %d roles, %d in the cast", len(st.roles), len(st.cast))
	}

	// Those still here can give a role to someone who left.
	st, _ = act(t, g, st, "p1", saveMsg(map[string]string{first: "p5"}))
	refused(t, g, st, "p4", saveMsg(rotated(st, 0)), codeNotPlaying)

	st, effects = expire(t, g, st)
	rr := msgs(effects, "")[0].GetRoleReveal()
	// p4's locked ballot says p1 and p1's says p5: one each. p5's own draft
	// was dropped, or p5 would lead two to one.
	if rr.GetWinnerId() != "" || !slices.Equal(rr.GetTiedIds(), []string{"p1", "p5"}) {
		t.Fatalf("reveal = %v", rr)
	}

	// Only p1 is here to defend, so the role is theirs by default: no bonus.
	st, effects = expire(t, g, st)
	tr := msgs(effects, "")[0].GetTieResult()
	if st.phase != phaseVerdict || tr.GetWinnerId() != "p1" || tr.GetOutcome() != pb.TieOutcome_TIE_OUTCOME_DEFAULT || tr.GetBonus() != 0 {
		t.Errorf("verdict = %v (phase %s)", tr, st.phase)
	}

	// The next round is dealt to the three who stayed.
	st = finishRound(t, g, st)
	if len(st.cast) != 3 {
		t.Errorf("round 2 has a cast of %d", len(st.cast))
	}
}

func TestTheLastPlayerWaitedOnLeaving(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAssign(t, g, st)
	for _, p := range []string{"p1", "p2", "p3"} {
		st, _ = act(t, g, st, p, saveMsg(rotated(st, 0)))
		st, _ = act(t, g, st, p, lockMsg)
	}
	_, effects := leave(t, g, st, "p4")
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("everyone left is done: clock = %v, want the settle pause", tm)
	}
}

func TestTooFewPlayersEndsTheMatch(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAssign(t, g, st)
	st, effects := leave(t, g, st, "p2")
	fr := msgs(effects, "")[0].GetFinalResult()
	if st.phase != phaseFinal || !fr.GetEndedEarly() || len(fr.GetStandings()) != 2 {
		t.Fatalf("two players left: %s, %v", st.phase, fr)
	}

	// Leaving the final screen, or leaving twice, changes nothing.
	for _, id := range []string{"p1", "p2", "nobody"} {
		next, effects := leave(t, g, st, id)
		if _, kept := clock(effects); next != st || !kept || len(effects) != 1 {
			t.Errorf("Leave(%s) on the final screen: %v", id, effects)
		}
	}
}

// TestATiedPlayerLeavingMidTieBreak: the vote goes on without waiting for
// their word, and they can still be voted for.
func TestATiedPlayerLeavingMidTieBreak(t *testing.T) {
	g, st, _ := tiedRound(t) // p1 and p2 are tied
	st, _ = expire(t, g, st) // → defence
	st, _ = act(t, g, st, "p2", defenceMsg("here"))
	st, effects := leave(t, g, st, "p1")
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("the only one still writing left: clock = %v", tm)
	}
	st, effects = expire(t, g, st)
	tv := msgs(effects, "")[0].GetTieVotePhase()
	if st.phase != phaseTieVote || len(tv.GetDefences()) != 2 || !slices.Equal(tv.GetVoterIds(), []string{"p3", "p4"}) {
		t.Fatalf("tie vote = %v", tv)
	}
	st, _ = act(t, g, st, "p3", tieVoteMsg("p1"))
	st, _ = act(t, g, st, "p4", tieVoteMsg("p1"))
	_, effects = expire(t, g, st)
	if tr := msgs(effects, "")[0].GetTieResult(); tr.GetWinnerId() != "p1" {
		t.Errorf("verdict = %v", tr)
	}
}
