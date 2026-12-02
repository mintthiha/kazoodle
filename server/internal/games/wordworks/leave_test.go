package wordworks

import (
	"slices"
	"testing"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

func leave(t *testing.T, g *Game, st *state, id string) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Leave(st, id)
	if err != nil {
		t.Fatalf("Leave: %v", err)
	}
	return next.(*state), effects
}

func TestALeaverStopsBeingWaitedOn(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAnswer(t, g, st)
	for _, p := range []string{"p1", "p2", "p3"} {
		st, _ = act(t, g, st, p, answerMsg(firstWords(st, p, 2)...))
	}
	st, effects := leave(t, g, st, "p4")
	timer, _ := clock(effects)
	if timer == nil || timer.After != st.times.settle {
		t.Errorf("the last one out did not settle the phase: %v", timer)
	}
	if st.isPresent("p4") {
		t.Error("p4 is still here")
	}
}

func TestWhatALeaverDidStands(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAnswer(t, g, st)
	st = answerAll(t, g, st)
	st, _ = expire(t, g, st) // → vote
	// p4 votes for p1, then leaves.
	st, _ = act(t, g, st, "p4", voteMsg(letterOf(st, "p1")))
	st, effects := leave(t, g, st, "p4")
	if _, kept := clock(effects); !kept {
		t.Error("a departure stopped the vote clock")
	}
	vp := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetVoteProgress() != nil }).GetVoteProgress()
	if vp.GetTotal() != 3 || vp.GetVoted() != 0 {
		t.Errorf("progress %v", vp)
	}
	// Others can still vote for p4's answer.
	st, _ = act(t, g, st, "p1", voteMsg(letterOf(st, "p4")))
	st, _ = expire(t, g, st) // → results
	if !slices.Contains(st.answers["p1"].voters, "p4") || st.answers["p4"].votes != 1 {
		t.Error("the leaver's vote, or the vote for their answer, was lost")
	}
	rows := rankPlayers(st.roster, st.present, st.ledger, st.round)
	last := rows[len(rows)-1]
	if last.id != "p4" || !last.left || last.score == 0 {
		t.Errorf("the leaver's standing %+v", last)
	}
}

func TestTooFewLeftEndsTheMatch(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	st, effects := leave(t, g, st, "p3")
	if st.phase != phaseFinal || !st.endedEarly {
		t.Fatalf("in %s", st.phase)
	}
	if find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetFinalResult() != nil }) == nil {
		t.Error("no final result")
	}
}

func TestLeavingQuietPhases(t *testing.T) {
	g, st := start(t, 4, "")
	for _, phase := range []phase{phaseIntro, phasePool, phaseResults, phaseStandings} {
		s := st.clone()
		s.phase = phase
		_, effects := leave(t, g, s, "p2")
		if len(effects) != 1 || effects[0] != (game.KeepTimer{}) {
			t.Errorf("%s: %v", phase, effects)
		}
	}
	// Someone who is not here, or a finished match, changes nothing.
	if next, _ := leave(t, g, st, "nobody"); len(next.present) != 4 {
		t.Error("a stranger left")
	}
}

func TestALeaverDuringAPauseDoesNotRestartTheClock(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAnswer(t, g, st)
	for _, p := range []string{"p1", "p2", "p3"} {
		st, _ = act(t, g, st, p, answerMsg(firstWords(st, p, 2)...))
	}
	st, _ = host(t, g, st, pauseMsg, st.now)
	_, effects := leave(t, g, st, "p4")
	if timer, _ := clock(effects); timer != nil {
		t.Errorf("a departure armed %v through the pause", timer)
	}
}
