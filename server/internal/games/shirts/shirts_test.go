package shirts

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name       string
		players    int
		options    string
		wantErr    bool
		wantRounds int
	}{
		{"too few", 2, "", true, 0},
		{"the fewest", 3, "", false, 2},
		{"the most", 12, "", false, 2},
		{"too many", 13, "", true, 0},
		{"one round", 4, `{"rounds": 1}`, false, 1},
		{"two rounds", 4, `{"rounds": 2}`, false, 2},
		{"too many rounds is clamped", 4, `{"rounds": 9}`, false, 2},
		{"bad options", 4, `{"rounds": "lots"}`, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts []byte
			if tt.options != "" {
				opts = []byte(tt.options)
			}
			st, effects, err := newTestGame().Init(players(tt.players), opts)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			s := st.(*state)
			if s.rounds != tt.wantRounds || s.phase != phaseIntro {
				t.Errorf("rounds %d phase %s", s.rounds, s.phase)
			}
			intro := msgs(effects, "")[0].GetRoundIntro()
			if intro.GetRound() != 1 || int(intro.GetRounds()) != tt.wantRounds || len(intro.GetPlayerIds()) != tt.players {
				t.Errorf("intro %v", intro)
			}
			if timer, _ := clock(effects); timer == nil || timer.After != defaultTimings.intro {
				t.Errorf("intro clock %v", timer)
			}
		})
	}
}

func TestDrawing(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "p1", drawMsg(0, scribble(1)), codeTooLate) // still the intro

	st, effects := expire(t, g, st)
	if st.phase != phaseDraw {
		t.Fatalf("phase %s", st.phase)
	}
	if dp := msgs(effects, "")[0].GetDrawPhase(); dp.GetCount() != 3 || dp.GetSeconds() != 180 || dp.GetSecondsEach() != 60 {
		t.Errorf("draw phase %v", dp)
	}
	if timer, _ := clock(effects); timer.After != 180*time.Second+defaultTimings.grace {
		t.Errorf("draw clock %v, want the shown time plus grace", timer.After)
	}
	// Each player gets their own ideas, one per drawing.
	var seen []string
	for _, p := range st.present {
		yd := msgs(effects, p)[0].GetYourDrawing()
		if len(yd.GetIdeas()) != 3 || yd.GetDone() != 0 {
			t.Errorf("%s: %v", p, yd)
		}
		for _, idea := range yd.GetIdeas() {
			if slices.Contains(seen, idea) {
				t.Errorf("idea %q given twice", idea)
			}
			seen = append(seen, idea)
		}
	}

	refused(t, g, st, "p1", drawMsg(1, scribble(1)), codeWrongIndex)
	refused(t, g, st, "p1", drawMsg(0, &pb.Drawing{}), codeDrawingEmpty)
	refused(t, g, st, "stranger", drawMsg(0, scribble(1)), codeNotPlaying)

	st, effects = act(t, g, st, "p1", drawMsg(0, scribble(1)))
	if yd := msgs(effects, "p1")[0].GetYourDrawing(); yd.GetDone() != 1 || !sameMessage(yd.GetDrawing(), scribble(1)) {
		t.Errorf("ack %v", yd)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a drawing restarted or stopped the phase clock")
	}
	refused(t, g, st, "p1", drawMsg(0, scribble(1)), codeWrongIndex) // sent twice

	st, _ = act(t, g, st, "p1", drawMsg(1, scribble(2)))
	st, _ = act(t, g, st, "p1", drawMsg(2, scribble(3)))
	refused(t, g, st, "p1", drawMsg(3, scribble(4)), codeAlreadyDone)

	progress := msgs(mustEffects(t, g, st, "p2", drawMsg(0, scribble(5))), "")[0].GetPhaseProgress()
	if !progress.GetPlayers()[0].GetDone() || progress.GetPlayers()[1].GetCount() != 1 {
		t.Errorf("progress %v", progress)
	}

	// The last drawing in cuts the clock short.
	st = drawAll(t, g, st)
	if !st.allDone() || len(st.art) != 9 {
		t.Fatalf("not done: %v", st.drawn)
	}
}

// mustEffects is act, returning only the effects.
func mustEffects(t *testing.T, g *Game, st *state, playerID string, msg *pb.ShirtsClientMessage) []game.Effect {
	t.Helper()
	_, effects := act(t, g, st, playerID, msg)
	return effects
}

func TestLastSubmissionSettlesThePhase(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	for _, p := range []string{"p1", "p2"} {
		for i := 0; i < 3; i++ {
			st, _ = act(t, g, st, p, drawMsg(i, scribble(i)))
		}
	}
	st, _ = act(t, g, st, "p3", drawMsg(0, scribble(0)))
	st, _ = act(t, g, st, "p3", drawMsg(1, scribble(0)))
	_, effects := act(t, g, st, "p3", drawMsg(2, scribble(0)))
	if timer, _ := clock(effects); timer == nil || timer.After != defaultTimings.settle {
		t.Errorf("clock after the last drawing: %v", timer)
	}
}

func TestSlogans(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	st, effects := expire(t, g, st) // nobody drew a thing; on to slogans
	if st.phase != phaseSlogans {
		t.Fatalf("phase %s", st.phase)
	}
	if sp := msgs(effects, "")[0].GetSloganPhase(); sp.GetMin() != 4 || sp.GetMax() != 8 || sp.GetMaxLength() != maxSloganLength {
		t.Errorf("slogan phase %v", sp)
	}

	refused(t, g, st, "p1", finishSlogansMsg, codeTooFewSlogans)
	refused(t, g, st, "p1", sloganMsg(0, "   "), codeSloganEmpty)
	refused(t, g, st, "p1", sloganMsg(1, "skipping ahead"), codeWrongIndex)

	st, effects = act(t, g, st, "p1", sloganMsg(0, "  hello   world "))
	if ys := msgs(effects, "p1")[0].GetYourSlogan(); !slices.Equal(ys.GetTexts(), []string{"hello world"}) || ys.GetDone() {
		t.Errorf("ack %v", ys)
	}
	refused(t, g, st, "p1", sloganMsg(0, "again"), codeWrongIndex)

	for i := 1; i < 8; i++ {
		st, _ = act(t, g, st, "p1", sloganMsg(i, fmt.Sprint("line ", i)))
	}
	if !st.doneWrite["p1"] {
		t.Error("writing the most allowed should count as done")
	}
	refused(t, g, st, "p1", sloganMsg(8, "one more"), codeAlreadyDone)
	refused(t, g, st, "p1", finishSlogansMsg, codeAlreadyDone)

	for i := 0; i < 4; i++ {
		st, _ = act(t, g, st, "p2", sloganMsg(i, fmt.Sprint("p2 line ", i)))
	}
	st, _ = act(t, g, st, "p2", finishSlogansMsg)
	refused(t, g, st, "p2", sloganMsg(4, "after done"), codeAlreadyDone)
}

func TestDesign(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	st = drawAll(t, g, st)
	st, _ = expire(t, g, st)
	st = writeAll(t, g, st)
	st, effects := expire(t, g, st)
	if st.phase != phaseDesign {
		t.Fatalf("phase %s", st.phase)
	}

	for _, p := range st.present {
		yh := msgs(effects, p)[0].GetYourHand()
		if len(yh.GetDrawings()) != 2 || len(yh.GetSlogans()) != 4 {
			t.Fatalf("%s was dealt %d drawings and %d slogans", p, len(yh.GetDrawings()), len(yh.GetSlogans()))
		}
		for _, d := range yh.GetDrawings() {
			if st.art[d.GetId()].author == p {
				t.Errorf("%s was dealt their own drawing", p)
			}
		}
		for _, s := range yh.GetSlogans() {
			if st.slogans[s.GetId()].author == p {
				t.Errorf("%s was dealt their own slogan", p)
			}
		}
	}

	h := st.hands["p1"]
	other := st.hands["p2"]
	refused(t, g, st, "p1", shirtMsg(other.art[0], h.slogans[0], nil), codeNotInHand)
	refused(t, g, st, "p1", shirtMsg(h.art[0], other.slogans[0], nil), codeNotInHand)
	refused(t, g, st, "p1", shirtMsg("", h.slogans[0], nil), codeNotInHand)
	refused(t, g, st, "p1", shirtMsg(h.art[0], h.slogans[0], &pb.Layout{ArtSize: 5}), codeLayoutBad)

	layout := &pb.Layout{ShirtColor: shirtColors[4], TextColor: inkColors[1], ArtX: 300, ArtY: 600, ArtSize: 900, Text: pb.TextPlacement_TEXT_PLACEMENT_TOP}
	st, effects = act(t, g, st, "p1", shirtMsg(h.art[1], h.slogans[2], layout))
	ys := msgs(effects, "p1")[0].GetYourShirt().GetShirt()
	if !sameMessage(ys.GetLayout(), layout) || ys.GetSlogan() != st.slogans[h.slogans[2]].text {
		t.Errorf("shirt %v", ys)
	}
	refused(t, g, st, "p1", shirtMsg(h.art[0], h.slogans[0], nil), codeAlreadyDone)

	// p2 designs; p3 never does, so the factory makes theirs.
	st, _ = act(t, g, st, "p2", shirtMsg(other.art[0], other.slogans[0], nil))
	st, effects = expire(t, g, st)
	if len(st.shirts) != 3 {
		t.Fatalf("%d shirts after design, want 3 (one made for p3)", len(st.shirts))
	}
	auto := st.shirts[2]
	if auto.designer != "p3" || auto.artID != st.hands["p3"].art[0] || auto.sloganID != st.hands["p3"].slogans[0] {
		t.Errorf("auto shirt %+v", auto)
	}
	if st.phase != phaseGallery || len(msgs(effects, "")[0].GetGallery().GetShirts()) != 3 {
		t.Errorf("phase %s", st.phase)
	}
	// The gallery says nothing about who made what.
	for _, sh := range msgs(effects, "")[0].GetGallery().GetShirts() {
		if sh.GetId() == "" || sh.GetDrawing() == nil || sh.GetSlogan() == "" {
			t.Errorf("gallery shirt %v", sh)
		}
	}
}

func TestBattles(t *testing.T) {
	g, st := start(t, 4, "")
	st = create(t, g, st)
	st, _ = expire(t, g, st) // gallery → battle 1
	if st.phase != phaseBattle {
		t.Fatalf("phase %s", st.phase)
	}
	champ, chal := st.show.champion, st.show.challenger()

	refused(t, g, st, "p1", voteMsg("t99"), codeNoSuchShirt)
	refused(t, g, st, "screen", voteMsg(champ), codeCannotVote)

	// Self-voting is fine: find whoever designed the champion and have them
	// vote for it.
	sh, _ := st.shirtByID(champ)
	st, effects := act(t, g, st, sh.designer, voteMsg(champ))
	if msgs(effects, sh.designer)[0].GetYourVote().GetShirtId() != champ {
		t.Error("no vote ack")
	}
	refused(t, g, st, sh.designer, voteMsg(chal), codeAlreadyVoted)
	if vp := msgs(effects, "")[0].GetVoteProgress(); vp.GetVoted() != 1 || vp.GetTotal() != 4 {
		t.Errorf("progress %v", vp)
	}

	// Two each: a tie, so a rematch.
	others := without(st.present, sh.designer)
	st, _ = act(t, g, st, others[0], voteMsg(champ))
	st, _ = act(t, g, st, others[1], voteMsg(chal))
	st, effects = act(t, g, st, others[2], voteMsg(chal))
	if timer, _ := clock(effects); timer.After != defaultTimings.settle {
		t.Error("the last vote should settle the battle")
	}
	st, effects = expire(t, g, st)
	br := msgs(effects, "")[0].GetBattleResult()
	if !br.GetTied() || br.GetWinnerId() != "" || br.GetLoser() != nil || br.GetChampionVotes() != 2 {
		t.Fatalf("result %v", br)
	}
	st, effects = expire(t, g, st)
	bp := msgs(effects, "")[0].GetBattlePhase()
	if !bp.GetRematch() || bp.GetChampionId() != champ || bp.GetChallengerId() != chal || bp.GetSeconds() != 15 {
		t.Fatalf("rematch %v", bp)
	}

	// Nobody votes in the rematch: tied again, the champion keeps its place.
	st, effects = expire(t, g, st)
	br = msgs(effects, "")[0].GetBattleResult()
	if !br.GetKeptOnTie() || br.GetWinnerId() != champ || br.GetStreak() != 1 {
		t.Fatalf("kept %v", br)
	}
	if lc := br.GetLoser(); lc.GetShirtId() != chal || lc.GetDesignerId() == "" || lc.GetArtistId() == "" || lc.GetWriterId() == "" {
		t.Errorf("loser credits %v", lc)
	}

	// The challenger takes the next battle outright.
	st, _ = expire(t, g, st)
	next := st.show.challenger()
	for _, p := range st.present {
		st, _ = act(t, g, st, p, voteMsg(next))
	}
	st, effects = expire(t, g, st)
	if br := msgs(effects, "")[0].GetBattleResult(); br.GetWinnerId() != next || br.GetStreak() != 1 || br.GetLoser().GetShirtId() != champ {
		t.Errorf("upset %v", br)
	}
}

func TestStaleTimerIsIgnored(t *testing.T) {
	g, st := start(t, 3, "")
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: "r0:draw:1:false"}})
	if err != nil || next != game.State(st) {
		t.Fatalf("a stale clock moved the match: %v", err)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale clock should leave the current one running")
	}
}

func TestHostControls(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "p1", nextMsg, codeNotHost)
	refused(t, g, st, "p1", finishMsg, codeNotHost)

	st, _ = host(t, g, st)
	if st.phase != phaseDraw {
		t.Fatalf("Next from the intro went to %s", st.phase)
	}
	_, _, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, finishMsg), FromHost: true})
	if rejectCode(err) != codeNotOver {
		t.Errorf("Finish mid-match: %v", err)
	}

	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, endMsg), FromHost: true})
	if err != nil {
		t.Fatal(err)
	}
	st = next.(*state)
	fr := msgs(effects, "")[0].GetFinalResult()
	if st.phase != phaseFinal || !fr.GetEndedEarly() || fr.GetChampionId() != "" {
		t.Errorf("ended: %s %v", st.phase, fr)
	}
	_, effects, err = g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, finishMsg), FromHost: true})
	if err != nil || len(effects) != 1 {
		t.Fatalf("Finish: %v %v", err, effects)
	}
	if end, ok := effects[0].(game.EndGame); !ok || end.Reason != "finished" {
		t.Errorf("Finish sent %v", effects)
	}
}

func TestLeave(t *testing.T) {
	t.Run("the last one still drawing leaving settles the phase", func(t *testing.T) {
		g, st := start(t, 3, "")
		st, _ = expire(t, g, st)
		for _, p := range []string{"p1", "p2"} {
			for i := 0; i < 3; i++ {
				st, _ = act(t, g, st, p, drawMsg(i, scribble(i)))
			}
		}
		next, effects, err := g.Leave(st, "p3")
		if err != nil {
			t.Fatal(err)
		}
		if timer, _ := clock(effects); timer == nil || timer.After != defaultTimings.settle {
			t.Errorf("clock %v", timer)
		}
		if got := next.(*state).present; !slices.Equal(got, []string{"p1", "p2"}) {
			t.Errorf("present %v", got)
		}
	})

	t.Run("a voter leaving mid-battle", func(t *testing.T) {
		g, st := start(t, 3, "")
		st = create(t, g, st)
		st, _ = expire(t, g, st)
		st, _ = act(t, g, st, "p1", voteMsg(st.show.champion))
		st, _ = act(t, g, st, "p2", voteMsg(st.show.champion))
		_, effects, err := g.Leave(st, "p3")
		if err != nil {
			t.Fatal(err)
		}
		if vp := msgs(effects, "")[0].GetVoteProgress(); vp.GetVoted() != 2 || vp.GetTotal() != 2 {
			t.Errorf("progress %v", vp)
		}
	})

	t.Run("down to one player ends the match", func(t *testing.T) {
		g, st := start(t, 3, "")
		next, _, _ := g.Leave(st, "p1")
		next, effects, _ := g.Leave(next, "p2")
		if s := next.(*state); s.phase != phaseFinal || !s.endedEarly {
			t.Errorf("phase %s", s.phase)
		}
		if msgs(effects, "")[0].GetFinalResult() == nil {
			t.Error("no final screen")
		}
	})

	t.Run("their shirt stays in the showdown", func(t *testing.T) {
		g, st := start(t, 3, `{"rounds": 1}`)
		st = create(t, g, st)
		next, _, err := g.Leave(st, "p1")
		if err != nil {
			t.Fatal(err)
		}
		if got := len(next.(*state).show.order); got != 3 {
			t.Errorf("%d shirts in the showdown after a leave, want 3", got)
		}
	})

	t.Run("someone not playing", func(t *testing.T) {
		g, st := start(t, 3, "")
		next, effects, _ := g.Leave(st, "screen")
		if next != game.State(st) {
			t.Error("state changed")
		}
		if _, kept := clock(effects); !kept {
			t.Error("the clock was dropped")
		}
	})
}

// TestWholeMatch plays every round to the end at each table size the spec
// asks to be verified, with the champion winning every battle, and checks
// what the final screen says.
func TestWholeMatch(t *testing.T) {
	for _, n := range []int{3, 8, 12} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			g, st := start(t, n, "")

			st = create(t, g, st)
			st = playShowdown(t, g, st, championWins)
			r1 := st.winners[0]
			if r1.wins != n-1 {
				t.Errorf("round 1 winner won %d, want %d", r1.wins, n-1)
			}
			st, _ = expire(t, g, st) // round winner → round 2 intro
			if st.round != 1 || st.phase != phaseIntro {
				t.Fatalf("round %d %s", st.round, st.phase)
			}

			st = create(t, g, st)
			// Round 2 asks for one drawing each, but deals two: the second
			// comes from round 1's leftovers.
			for _, p := range st.present {
				if len(st.hands[p].art) != 2 {
					t.Errorf("round 2 dealt %s %d drawings", p, len(st.hands[p].art))
				}
			}
			st = playShowdown(t, g, st, championWins)
			st, effects := expire(t, g, st)
			if !st.isFinal() || !msgs(effects, "")[0].GetRoundIntro().GetFinal() {
				t.Fatalf("no final: round %d %s", st.round, st.phase)
			}

			st, effects = expire(t, g, st)
			if gal := msgs(effects, "")[0].GetGallery(); !gal.GetFinal() || len(gal.GetShirts()) != 2 {
				t.Fatalf("final gallery %v", gal)
			}
			// The final goes to round 2's winner, the challenger.
			st = playShowdown(t, g, st, func(_, challenger, _ string) string { return challenger })
			st, effects = expire(t, g, st)
			if st.phase != phaseFinal {
				t.Fatalf("phase %s", st.phase)
			}

			fr := msgs(effects, "")[0].GetFinalResult()
			if fr.GetChampionId() != st.winners[1].shirtID || fr.GetEndedEarly() {
				t.Errorf("champion %q, want round 2's %q", fr.GetChampionId(), st.winners[1].shirtID)
			}
			if len(fr.GetShirts()) != 2*n || len(fr.GetCredits()) != 2*n || len(fr.GetRounds()) != 3 {
				t.Errorf("%d shirts, %d credits, %d rounds", len(fr.GetShirts()), len(fr.GetCredits()), len(fr.GetRounds()))
			}
			if fr.GetBestStreak() != int32(n-1) || fr.GetBestStreakId() != r1.shirtID {
				t.Errorf("best streak %d by %s", fr.GetBestStreak(), fr.GetBestStreakId())
			}
			// No card was ever printed twice.
			printed := make(map[string]bool)
			for _, sh := range st.shirts {
				for _, id := range []string{sh.artID, sh.sloganID} {
					if printed[id] {
						t.Errorf("%s printed twice", id)
					}
					printed[id] = true
				}
			}
		})
	}
}

func TestOneRoundHasNoFinal(t *testing.T) {
	g, st := start(t, 3, `{"rounds": 1}`)
	st = create(t, g, st)
	st = playShowdown(t, g, st, championWins)
	st, effects := expire(t, g, st)
	if st.phase != phaseFinal {
		t.Fatalf("phase %s", st.phase)
	}
	if fr := msgs(effects, "")[0].GetFinalResult(); fr.GetChampionId() != st.winners[0].shirtID {
		t.Errorf("champion %q", fr.GetChampionId())
	}
}

func TestAShowdownWithOneShirtCrownsItAtOnce(t *testing.T) {
	g, st := start(t, 3, `{"rounds": 1}`)
	st = create(t, g, st)
	one := st.clone()
	one.openShowdown([]string{st.shirts[0].id})
	if one.phase != phaseRoundWinner || one.champion() != st.shirts[0].id {
		t.Fatalf("phase %s champion %q", one.phase, one.champion())
	}
	// Screens never saw a gallery, so the winner comes with one.
	sent := msgs(enter(one), "")
	if len(sent) != 2 || len(sent[0].GetGallery().GetShirts()) != 1 || sent[1].GetRoundWinner().GetShirtId() != st.shirts[0].id {
		t.Errorf("sent %v", sent)
	}
}

func TestATinyPoolIsSharedOut(t *testing.T) {
	g, st := start(t, 3, `{"rounds": 1}`)
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p1", drawMsg(0, scribble(1)))
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p1", sloganMsg(0, "the only slogan"))
	st, _ = expire(t, g, st)
	// One drawing and one slogan: everyone is dealt the same two cards, p1
	// included, because a full hand beats an empty one. Three shirts share
	// them, which is the price of a near-empty pool.
	for _, p := range st.present {
		if h := st.hands[p]; len(h.art) != 1 || len(h.slogans) != 1 {
			t.Fatalf("%s dealt %v", p, h)
		}
	}
	st, _ = expire(t, g, st)
	if len(st.shirts) != 3 || st.phase != phaseGallery {
		t.Fatalf("%d shirts, phase %s", len(st.shirts), st.phase)
	}
}

func TestNobodyMakesAnything(t *testing.T) {
	g, st := start(t, 3, "")
	for st.phase != phaseFinal {
		st, _ = expire(t, g, st)
	}
	// Two empty rounds, no final, no champion.
	if len(st.winners) != 2 || st.champion() != "" || len(st.shirts) != 0 {
		t.Errorf("winners %v shirts %d", st.winners, len(st.shirts))
	}
}

func TestAShirtWithNoSlogan(t *testing.T) {
	g, st := start(t, 3, `{"rounds": 1}`)
	st, _ = expire(t, g, st)
	st = drawAll(t, g, st)
	st, _ = expire(t, g, st)
	st, _ = expire(t, g, st) // nobody wrote a slogan
	h := st.hands["p1"]
	if len(h.slogans) != 0 {
		t.Fatalf("dealt slogans from an empty pool: %v", h.slogans)
	}
	// With no slogans to pick, leaving the slogan out is the only valid shirt.
	refused(t, g, st, "p1", shirtMsg(h.art[0], "s1", nil), codeNotInHand)
	st, effects := act(t, g, st, "p1", shirtMsg(h.art[0], "", nil))
	if sh := msgs(effects, "p1")[0].GetYourShirt().GetShirt(); sh.GetSlogan() != "" || sh.GetDrawing() == nil {
		t.Errorf("shirt %v", sh)
	}
	_ = st
}

func TestAFinalNeedsTwoRoundWinners(t *testing.T) {
	g, st := start(t, 3, "")
	st = create(t, g, st)
	st = playShowdown(t, g, st, championWins)
	r1 := st.winners[0].shirtID

	st, _ = expire(t, g, st)
	for st.phase != phaseDesign {
		st, _ = expire(t, g, st)
	}
	// Empty every hand, as if the pool had nothing left to give, so round 2
	// makes no shirts.
	st.hands = map[string]hand{}
	st, _ = expire(t, g, st)
	if st.phase != phaseRoundWinner || st.winners[1].shirtID != "" {
		t.Fatalf("phase %s winners %v", st.phase, st.winners)
	}
	st, effects := expire(t, g, st)
	if st.phase != phaseFinal {
		t.Fatalf("one round winner should skip the final, got %s", st.phase)
	}
	if fr := msgs(effects, "")[0].GetFinalResult(); fr.GetChampionId() != r1 {
		t.Errorf("champion %q, want round 1's %q", fr.GetChampionId(), r1)
	}
}

func TestRoundTwoDealsRoundOneLeftovers(t *testing.T) {
	g, st := start(t, 3, "")
	st = create(t, g, st)
	st = playShowdown(t, g, st, championWins)
	st, _ = expire(t, g, st)
	// Round 2 with nothing new made at all: hands come only from leftovers.
	for st.phase != phaseDesign {
		st, _ = expire(t, g, st)
	}
	for _, p := range st.present {
		h := st.hands[p]
		if len(h.art) != 2 || len(h.slogans) != 4 {
			t.Errorf("%s dealt %d drawings and %d slogans from leftovers", p, len(h.art), len(h.slogans))
		}
		for _, id := range append(slices.Clone(h.art), h.slogans...) {
			if st.used[id] {
				t.Errorf("%s dealt %s, already printed in round 1", p, id)
			}
		}
	}
}

func TestAdvanceDoesNotChangeItsInput(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	before := fmt.Sprintf("%v %v %v", st.drawn, len(st.art), st.phase)
	_, _ = act(t, g, st, "p1", drawMsg(0, scribble(1)))
	if after := fmt.Sprintf("%v %v %v", st.drawn, len(st.art), st.phase); after != before {
		t.Errorf("Advance changed the state it was given: %s → %s", before, after)
	}
}
