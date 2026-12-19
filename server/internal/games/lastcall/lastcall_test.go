package lastcall

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name    string
		players int
		options string
		wantErr bool
	}{
		{"too few", 2, "", true},
		{"the fewest", 3, "", false},
		{"the most", 12, "", false},
		{"too many", 13, "", true},
		{"bad options", 4, "{", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, effects, err := newTestGame(1).Init(players(tt.players), []byte(tt.options))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err %v", err)
			}
			if err != nil {
				return
			}
			if got := len(st.(*state).living()); got != tt.players {
				t.Errorf("%d alive", got)
			}
			if timer, _ := clock(effects); timer == nil || msgs(effects, "")[0].GetMatchIntro() == nil {
				t.Errorf("effects %v", effects)
			}
		})
	}
}

func TestReadOptions(t *testing.T) {
	tests := []struct {
		name           string
		in             *pb.StartOptions
		fewest, most   int
		secondsPerTurn int
	}{
		{"defaults", &pb.StartOptions{}, 6, 9, 15},
		{"too small", &pb.StartOptions{MaxRounds: 1, QuestionSeconds: 1}, 2, 3, 10},
		{"too large", &pb.StartOptions{MaxRounds: 99, QuestionSeconds: 99}, 10, 15, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := readOptions(tt.in)
			if o.minRounds != tt.fewest || o.maxRounds != tt.most || o.question != time.Duration(tt.secondsPerTurn)*time.Second {
				t.Errorf("%+v", o)
			}
		})
	}
}

func TestWhoGoesDown(t *testing.T) {
	t.Run("the living who were wrong, never a ghost", func(t *testing.T) {
		g, st := start(t, 5, "")
		st = until(t, g, st, phaseQuestion)
		st.setAlive("p05", false)
		st = answerAll(t, g, st, "p01", "p05")
		st, effects := expire(t, g, st)
		if !slices.Equal(st.atRisk, []string{"p01"}) || st.reason != pb.FloorReason_FLOOR_REASON_WRONG {
			t.Errorf("%v because %s", st.atRisk, st.reason)
		}
		if st.players["p02"].money != rewardTrivia || st.players["p01"].money != 0 {
			t.Errorf("money %v", st.players)
		}
		qr := msgs(effects, "")[0].GetQuestionReveal()
		if len(qr.GetPicks()) != 5 || int(qr.GetCorrect()) != st.question.correct {
			t.Errorf("reveal %v", qr)
		}
	})

	t.Run("not answering is wrong", func(t *testing.T) {
		g, st := start(t, 3, "")
		st = until(t, g, st, phaseReveal)
		if len(st.atRisk) != 3 {
			t.Errorf("at risk %v", st.atRisk)
		}
	})

	// The spec: too many safe rounds in a row and all the living go.
	for _, tt := range []struct{ players, limit int }{{3, 3}, {4, 3}, {5, 2}, {12, 2}} {
		g, st := start(t, tt.players, "")
		for round := 1; round <= tt.limit; round++ {
			st = until(t, g, st, phaseQuestion)
			st = answerAll(t, g, st)
			st, _ = expire(t, g, st)
			if round < tt.limit && len(st.atRisk) != 0 {
				t.Fatalf("%d players: sent down after %d safe rounds", tt.players, round)
			}
		}
		if len(st.atRisk) != tt.players || st.reason != pb.FloorReason_FLOOR_REASON_STREAK {
			t.Errorf("%d players: %v because %s", tt.players, st.atRisk, st.reason)
		}
		if st.safeRuns != 0 {
			t.Error("the run of safe rounds did not start again")
		}
	}
}

func TestAnswersAreFinal(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "p01", pickMsg(0), codeTooLate)
	st = until(t, g, st, phaseQuestion)
	refused(t, g, st, "p01", pickMsg(4), codeBadMove)
	refused(t, g, st, "p01", pickMsg(-1), codeBadMove)
	refused(t, g, st, "zz", pickMsg(0), codeNotPlaying)
	st, effects := act(t, g, st, "p01", pickMsg(1))
	if _, kept := clock(effects); !kept {
		t.Error("one answer of three restarted the clock")
	}
	refused(t, g, st, "p01", pickMsg(1), codeAlreadyDone)
	refused(t, g, st, "p01", pickMsg(2), codeAlreadyDone)
	st, _ = act(t, g, st, "p02", pickMsg(1))
	_, effects = act(t, g, st, "p03", pickMsg(1))
	if timer, _ := clock(effects); timer == nil || timer.After != defaultTimings.settle {
		t.Errorf("everyone is done and the clock says %v", timer)
	}
}

func TestStaleTimersAreIgnored(t *testing.T) {
	g, st := start(t, 3, "")
	old := st.tag()
	st = until(t, g, st, phaseQuestion)
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: old}})
	if err != nil || next.(*state).phase != phaseQuestion {
		t.Fatalf("%v, %v", next, err)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale timer stopped the running one")
	}
}

// atFloor is a match whose next floor is a given challenge with p01 (and as
// many more as asked) at risk.
func atFloor(t *testing.T, n, risk int, kind pb.Challenge) (*Game, *state) {
	t.Helper()
	g, st := start(t, n, "")
	st = until(t, g, st, phaseQuestion)
	for c := range challenges {
		if c != kind {
			st.opts.disabled = append(st.opts.disabled, c)
		}
	}
	st = answerAll(t, g, st, st.present[:risk]...)
	st, _ = expire(t, g, st) // → reveal
	st, _ = expire(t, g, st) // → floor intro
	if st.floor == nil || st.floor.kind != kind {
		t.Fatalf("the floor is %v, want %s", st.floor, kind)
	}
	return g, st
}

func TestPoisonRound(t *testing.T) {
	g, st := atFloor(t, 4, 1, pb.Challenge_CHALLENGE_POISON)
	st, _ = expire(t, g, st)
	refused(t, g, st, "p01", moveMsg(poisonMove(0)), codeNotYours)
	refused(t, g, st, "p02", moveMsg(drinkMove(0)), codeBadMove)
	refused(t, g, st, "p02", moveMsg(poisonMove(99)), codeBadMove)
	refused(t, g, st, "p02", moveMsg(betMove("p01")), codeNotYours)
	var effects []game.Effect
	for _, id := range []string{"p02", "p03", "p04"} {
		st, effects = act(t, g, st, id, moveMsg(poisonMove(1)))
		for _, m := range msgs(effects, "") {
			if m.GetProgress() == nil {
				t.Errorf("poisoning a glass was broadcast: %v", m)
			}
		}
	}
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p01", moveMsg(drinkMove(1)))
	st, effects = expire(t, g, st)
	if st.phase != phaseFloorReveal || st.players["p01"].alive {
		t.Fatalf("phase %s, p01 %+v", st.phase, st.players["p01"])
	}
	if got := st.players["p02"].money; got != rewardTrivia+rewardPoisoner {
		t.Errorf("p02 has $%d", got)
	}
	if len(msgs(effects, "")[0].GetFloorReveal().GetPoisonings()) != 3 {
		t.Error("the reveal does not say who poisoned what")
	}
}

func TestBets(t *testing.T) {
	g, st := atFloor(t, 5, 2, pb.Challenge_CHALLENGE_BETRAY)
	st, _ = expire(t, g, st)
	refused(t, g, st, "p01", moveMsg(betMove("p02")), codeNotYours)
	refused(t, g, st, "p03", moveMsg(betMove("p04")), codeBadMove)
	st, effects := act(t, g, st, "p03", moveMsg(betMove("p02")))
	if _, kept := clock(effects); !kept || len(msgs(effects, "")) != 0 {
		t.Error("a bet moved the clock, or was broadcast")
	}
	refused(t, g, st, "p03", moveMsg(betMove("")), codeAlreadyDone)
	st, _ = act(t, g, st, "p04", moveMsg(betMove("")))
	st, _ = act(t, g, st, "p01", moveMsg(betrayMove(true)))
	st, _ = act(t, g, st, "p02", moveMsg(betrayMove(false)))
	before := st.players["p04"].money
	st, _ = expire(t, g, st)
	if st.players["p02"].alive || !st.players["p01"].alive {
		t.Fatal("the wrong one died")
	}
	if got := st.players["p03"].money; got != rewardTrivia+rewardBet {
		t.Errorf("a right bet left $%d", got)
	}
	if st.players["p04"].money != before {
		t.Error("a wrong bet paid")
	}
}

func TestSketchRound(t *testing.T) {
	g, st := atFloor(t, 5, 3, pb.Challenge_CHALLENGE_SKETCH)
	st, effects := expire(t, g, st)
	if msgs(effects, "")[0].GetFloorStep().GetPrompt() == "" {
		t.Error("nothing to draw")
	}
	st, effects = act(t, g, st, "p01", moveMsg(drawMove(1, 1, 2, 2)))
	if got := msgs(effects, "p01")[0].GetYourMove().GetMove().GetDrawing(); got == nil || len(got.Strokes) != 0 {
		t.Errorf("the drawing came back: %v", got)
	}
	st, _ = act(t, g, st, "p02", moveMsg(drawMove(5, 5)))
	st, effects = expire(t, g, st) // p03 never drew
	entries := msgs(effects, "")[0].GetFloorStep().GetEntries()
	if st.floor.current().kind != pb.Step_STEP_VOTE || len(entries) != 2 {
		t.Fatalf("step %v, entries %v", st.floor.current(), entries)
	}
	own := msgs(effects, "p01")[0].GetYourEntry().GetEntryId()
	refused(t, g, st, "p01", moveMsg(voteMove(own)), codeOwnEntry)
	refused(t, g, st, "p04", moveMsg(voteMove("Z")), codeBadMove)
	for _, id := range []string{"p02", "p03", "p04", "p05"} {
		st, _ = act(t, g, st, id, moveMsg(voteMove(own)))
	}
	st, _ = expire(t, g, st)
	if st.players["p01"].alive || !st.players["p02"].alive || st.players["p03"].alive {
		t.Errorf("want p01 (voted out) and p03 (drew nothing) dead: %+v", st.players)
	}
}

func TestMemoryIsOnlyShownOnce(t *testing.T) {
	g, st := atFloor(t, 3, 2, pb.Challenge_CHALLENGE_MEMORY)
	st, effects := expire(t, g, st)
	if got := msgs(effects, "")[0].GetFloorStep(); len(got.GetLit()) != 6 || got.GetStep() != pb.Step_STEP_WATCH {
		t.Fatalf("watch step %v", got)
	}
	refused(t, g, st, "p01", moveMsg(tilesMove(1)), codeNotYours)
	_, effects = expire(t, g, st)
	if got := msgs(effects, "")[0].GetFloorStep(); len(got.GetLit()) != 0 || got.GetLitCount() != 6 {
		t.Fatalf("play step %v", got)
	}
}

func TestSumsGoOneAtATime(t *testing.T) {
	g, st := atFloor(t, 3, 2, pb.Challenge_CHALLENGE_SUMS)
	st, effects := expire(t, g, st)
	first := msgs(effects, "p01")[0].GetYourSum()
	if first.GetIndex() != 0 || first.GetText() == "" || len(msgs(effects, "p03")) != 0 {
		t.Fatalf("first sum %v", first)
	}
	st, effects = act(t, g, st, "p01", moveMsg(sumMove(0, st.floor.sums[0].answer)))
	second := msgs(effects, "p01")[0].GetYourSum()
	if second.GetIndex() != 1 || second.GetCorrect() != 1 || second.GetLockedMs() != 0 {
		t.Errorf("second sum %v", second)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a sum restarted the clock")
	}
	_, effects = act(t, g, st, "p01", moveMsg(sumMove(1, -5)))
	if got := msgs(effects, "p01")[0].GetYourSum(); got.GetLockedMs() != int32(sumLock.Milliseconds()) {
		t.Errorf("after a wrong answer %v", got)
	}
}

func TestEveryoneDeadBringsOneBack(t *testing.T) {
	g, st := start(t, 4, "")
	st = until(t, g, st, phaseQuestion)
	st.pay("p03", 50)
	st = until(t, g, st, phaseFloorReveal)
	for _, id := range st.present {
		st.setAlive(id, false)
	}
	st.pay("p03", 1_000_000)
	st, effects := expire(t, g, st)
	if !slices.Equal(st.living(), []string{"p03"}) {
		t.Errorf("alive %v", st.living())
	}
	if got := msgs(effects, "")[0].GetRoundResults(); got.GetRevivedId() != "p03" || got.GetEscapeNext() {
		t.Errorf("results %v", got)
	}
}

func TestWhatComesAfterARound(t *testing.T) {
	tests := []struct {
		name     string
		round    int
		living   int
		showdown bool
		want     afterRound
	}{
		{"several alive, more rounds", 3, 3, false, afterQuestion},
		{"one alive too early", 5, 1, false, afterQuestion},
		{"one alive after enough rounds", 6, 1, false, afterEscape},
		{"several alive and no rounds left", 9, 2, false, afterShowdown},
		{"one alive and no rounds left", 9, 1, false, afterEscape},
		{"the showdown has been", 9, 2, true, afterEscape},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, st := start(t, 4, "")
			st.round, st.showdown = tt.round, tt.showdown
			for i, id := range st.present {
				st.setAlive(id, i < tt.living)
			}
			if got := st.after(); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// TestShowdownThenEscape: the rounds run out with everyone alive, one walks
// out of the Showdown, and the race starts with everyone in it.
func TestShowdownThenEscape(t *testing.T) {
	g, st := start(t, 4, `{"maxRounds":3}`)
	st.round = 3
	st.phase = phaseResults
	st.pay("p02", 10)
	st, effects := expire(t, g, st)
	intro := msgs(effects, "")[0].GetFloorIntro()
	if intro.GetReason() != pb.FloorReason_FLOOR_REASON_SHOWDOWN || len(intro.GetAtRiskIds()) != 4 || intro.GetTarget() != 0 {
		t.Fatalf("intro %v", intro)
	}
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p04", moveMsg(sumMove(0, st.floor.sums[0].answer)))
	st = until(t, g, st, phaseEscapeIntro)
	if st.run.body != "p04" || len(st.run.runners) != 4 {
		t.Fatalf("race %+v", st.run)
	}
	st, effects = expire(t, g, st)
	if q := msgs(effects, "")[0].GetEscapeQuestion(); len(q.GetOptions()) != 3 || q.GetTurn() != 1 {
		t.Errorf("question %v", q)
	}
	refused(t, g, st, "p04", selectMsg(2), codeBadMove) // the living judge two
	refused(t, g, st, "p01", selectMsg(0, 0), codeBadMove)
	st, _ = act(t, g, st, "p01", selectMsg(2))
	refused(t, g, st, "p01", selectMsg(), codeAlreadyDone)
}

func TestPauseAndResume(t *testing.T) {
	g, st := start(t, 3, "")
	st = until(t, g, st, phaseQuestion)
	refused(t, g, st, "p01", pauseMsg, codeNotHost)
	st, effects := host(t, g, st, pauseMsg, t0.Add(5*time.Second))
	if timer, kept := clock(effects); timer != nil || kept {
		t.Error("the clock is still running")
	}
	if got := msgs(effects, "")[0].GetPaused().GetSeconds(); got != 12 { // 15 + 1.5 grace − 5
		t.Errorf("%d seconds left", got)
	}
	refused(t, g, st, "p01", pickMsg(0), codePaused)
	old := st.tag()
	st, effects = host(t, g, st, resumeMsg, t0.Add(time.Hour))
	if timer, _ := clock(effects); timer == nil || timer.After != 11500*time.Millisecond || timer.Tag == old {
		t.Errorf("resumed with %v", timer)
	}
	refused(t, g, st, "screen", resumeMsg, codeNotPaused)
}

func TestEndAndFinish(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "screen", finishMsg, codeNotOver)
	st, effects := host(t, g, st, endMsg, t0)
	if got := msgs(effects, "")[0].GetGameOver(); got.GetEnding() != pb.Ending_ENDING_EARLY || got.GetWinnerId() != "" {
		t.Errorf("game over %v", got)
	}
	refused(t, g, st, "screen", nextMsg, codeMatchOver)
	_, effects = host(t, g, st, finishMsg, t0)
	if _, ok := effects[0].(game.EndGame); !ok {
		t.Errorf("effects %v", effects)
	}
}

func TestLeave(t *testing.T) {
	t.Run("the last one everyone was waiting on", func(t *testing.T) {
		g, st := start(t, 3, "")
		st = until(t, g, st, phaseQuestion)
		st, _ = act(t, g, st, "p01", pickMsg(0))
		st, _ = act(t, g, st, "p02", pickMsg(0))
		st, effects := leave(t, g, st, "p03")
		if timer, _ := clock(effects); timer == nil {
			t.Error("the question is still waiting for someone who left")
		}
		if got := st.standings(); len(got) != 3 || !got[slices.IndexFunc(got, func(s *pb.Standing) bool { return s.PlayerId == "p03" })].Left {
			t.Errorf("standings %v", got)
		}
	})
	t.Run("too few left", func(t *testing.T) {
		g, st := start(t, 3, "")
		st, _ = leave(t, g, st, "p01")
		if st.phase == phaseOver {
			t.Fatal("two can carry on")
		}
		st, _ = leave(t, g, st, "p02")
		if st.phase != phaseOver || st.ending != pb.Ending_ENDING_EARLY {
			t.Errorf("phase %s, ending %s", st.phase, st.ending)
		}
	})
	t.Run("a spectator leaving changes nothing", func(t *testing.T) {
		g, st := start(t, 3, "")
		next, effects := leave(t, g, st, "zz")
		if _, kept := clock(effects); next != st || !kept {
			t.Error("it did")
		}
	})
	t.Run("everyone at risk leaves before the floor", func(t *testing.T) {
		g, st := atFloor(t, 4, 1, pb.Challenge_CHALLENGE_SUMS)
		st, _ = leave(t, g, st, "p01")
		st, _ = expire(t, g, st)
		if st.phase != phaseResults {
			t.Errorf("phase %s", st.phase)
		}
	})
	t.Run("the survivor leaves before the escape", func(t *testing.T) {
		g, st := start(t, 4, "")
		st.round, st.phase = 6, phaseResults
		for _, id := range []string{"p02", "p03", "p04"} {
			st.setAlive(id, false)
		}
		st.pay("p03", 10)
		st, _ = leave(t, g, st, "p01")
		st = until(t, g, st, phaseEscapeIntro)
		if st.run.body == "" || !st.isPresent(st.run.body) {
			t.Errorf("nobody has the body: %+v", st.run)
		}
	})
	t.Run("the winner leaves during the results", func(t *testing.T) {
		g, st := escaping(t, 3)
		st.run.runners[st.run.body] = runner{distance: 0}
		st, _ = expire(t, g, st)
		if st.winner != "p01" {
			t.Fatalf("winner %q", st.winner)
		}
		st, _ = leave(t, g, st, "p01")
		if st.winner == "p01" || (st.ending == pb.Ending_ENDING_ESCAPED) {
			t.Errorf("winner %q by %s, though nobody else got out", st.winner, st.ending)
		}
	})
}

// escaping is a match of n in the first turn of the Escape, with p01 alive.
func escaping(t *testing.T, n int) (*Game, *state) {
	t.Helper()
	g, st := start(t, n, "")
	st.round, st.phase = 6, phaseResults
	for _, id := range st.present[1:] {
		st.setAlive(id, false)
	}
	return g, until(t, g, st, phaseEscape)
}

// TestRandomMatchesAlwaysEnd is the one that looks for whatever the others did
// not think of. It plays hundreds of whole matches at every table size with
// players who answer, answer badly, say nothing, pause, skip and leave at
// random, and checks what must hold throughout:
//
//   - the match reaches a final screen, in a bounded number of phases;
//   - whenever the clock is meant to be running, it is;
//   - a handler never changes the state it was given;
//   - nobody dead is counted alive, and the winner is someone still here.
func TestRandomMatchesAlwaysEnd(t *testing.T) {
	endings := map[pb.Ending]int{}
	played := map[pb.Challenge]int{}
	for seed := range uint64(400) {
		r := rand.New(rand.NewPCG(seed, 99))
		n := minPlayers + int(seed)%(maxPlayers-minPlayers+1)
		g := newTestGame(seed)
		init, effects, err := g.Init(players(n), nil)
		if err != nil {
			t.Fatal(err)
		}
		st := init.(*state)
		now := t0
		armed, _ := clock(effects)

		take := func(next game.State, effects []game.Effect, before string, was *state) {
			if after := was.tag(); after != before {
				t.Fatalf("seed %d: a handler changed the state it was given", seed)
			}
			timer, kept := clock(effects)
			if timer != nil {
				armed = timer
			} else if !kept {
				armed = nil
			}
			st = next.(*state)
			for _, m := range msgs(effects, "") {
				if _, err := protojson.Marshal(m); err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
			}
			if st.phase != phaseOver && !st.paused && (armed == nil || armed.Tag != st.tag()) {
				t.Fatalf("seed %d: in %s with no clock running (%v)", seed, st.tag(), armed)
			}
		}

		steps := 0
		for ; st.phase != phaseOver; steps++ {
			if steps > 4000 {
				t.Fatalf("seed %d: stuck in %s", seed, st.tag())
			}
			now = now.Add(time.Duration(r.IntN(3000)) * time.Millisecond)
			before, was := st.tag(), st
			switch roll := r.IntN(1000); {
			case roll < 2 && len(st.present) > 0:
				next, effects, err := g.Leave(st, st.present[r.IntN(len(st.present))])
				if err != nil {
					t.Fatal(err)
				}
				take(next, effects, before, was)
			case roll < 12:
				msg := pauseMsg
				if st.paused {
					msg = resumeMsg
				}
				next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, msg), Now: now})
				if err != nil {
					t.Fatal(err)
				}
				take(next, effects, before, was)
			case roll < 150 || len(st.actors()) == 0:
				ev := game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, nextMsg), Now: now}
				if armed != nil {
					ev = game.Event{Timer: &game.TimerFired{Tag: armed.Tag}, Now: now}
				}
				next, effects, err := g.Advance(st, ev)
				if err != nil {
					t.Fatal(err)
				}
				take(next, effects, before, was)
			default:
				id := st.present[r.IntN(len(st.present))]
				next, effects, err := g.Advance(st, game.Event{PlayerID: id, Data: encode(t, randomMsg(st, id, r)), Now: now})
				if code := rejectCode(err); code == "<other>" {
					t.Fatalf("seed %d: %v", seed, err)
				} else if code == "" {
					take(next, effects, before, was)
				}
			}
		}
		endings[st.ending]++
		for _, c := range st.challenges {
			played[c]++
		}
		if st.ending == pb.Ending_ENDING_UNSPECIFIED || (st.winner != "") == (st.ending == pb.Ending_ENDING_EARLY) {
			t.Errorf("seed %d: winner %q by %s", seed, st.winner, st.ending)
		}
		if st.winner != "" && !st.isPresent(st.winner) {
			t.Errorf("seed %d: %s won after leaving", seed, st.winner)
		}
		if st.round > st.opts.maxRounds || (st.run != nil && st.run.turn > maxTurns+1) {
			t.Errorf("seed %d: %d rounds, %d turns", seed, st.round, st.run.turn)
		}
	}
	t.Logf("endings %v, challenges %v", endings, played)
	if len(played) != len(challenges) {
		t.Errorf("only %d of %d challenges were ever played", len(played), len(challenges))
	}
}

// randomMsg is something this player might send now: usually allowed, often
// badly judged.
func randomMsg(st *state, id string, r *rand.Rand) *pb.LastcallClientMessage {
	switch st.phase {
	case phaseQuestion:
		if r.IntN(2) == 0 {
			return pickMsg(st.question.correct)
		}
		return pickMsg(r.IntN(4))
	case phaseEscape:
		sel := []int32{}
		for i := range st.run.optionsFor(id) {
			if right := st.run.options[i].belongs; right == (r.IntN(4) > 0) {
				sel = append(sel, int32(i))
			}
		}
		return selectMsg(sel...)
	}
	f := st.floor
	if f == nil {
		return pickMsg(0)
	}
	if !slices.Contains(f.risk, id) && f.takesBets() {
		if len(f.risk) == 0 || r.IntN(4) == 0 {
			return moveMsg(betMove(""))
		}
		return moveMsg(betMove(f.risk[r.IntN(len(f.risk))]))
	}
	if f.at(pb.Step_STEP_VOTE) {
		if len(f.ballot) == 0 {
			return moveMsg(voteMove("A"))
		}
		return moveMsg(voteMove(f.ballot[r.IntN(len(f.ballot))].id))
	}
	switch f.kind {
	case pb.Challenge_CHALLENGE_POISON:
		if f.at(pb.Step_STEP_POISON) {
			return moveMsg(poisonMove(int32(r.IntN(f.glasses))))
		}
		return moveMsg(drinkMove(int32(r.IntN(f.glasses))))
	case pb.Challenge_CHALLENGE_MEMORY:
		return moveMsg(tilesMove(f.lit[:r.IntN(len(f.lit)+1)]...))
	case pb.Challenge_CHALLENGE_SCRAMBLE:
		return moveMsg(wordMove(f.letters[0] + f.letters[1] + f.letters[2]))
	case pb.Challenge_CHALLENGE_SUMS:
		run := f.runs[id]
		if run.index >= len(f.sums) {
			return moveMsg(sumMove(run.index, 0))
		}
		return moveMsg(sumMove(run.index, f.sums[run.index].answer+r.IntN(2)))
	case pb.Challenge_CHALLENGE_SKETCH:
		return moveMsg(drawMove(1, 1, 500, 500))
	case pb.Challenge_CHALLENGE_GREED:
		return moveMsg(takeMove(int32(100 * (1 + r.IntN(20)))))
	case pb.Challenge_CHALLENGE_BETRAY:
		return moveMsg(betrayMove(r.IntN(2) == 0))
	default:
		return moveMsg(textMove("an answer"))
	}
}
