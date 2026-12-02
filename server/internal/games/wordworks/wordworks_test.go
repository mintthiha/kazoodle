package wordworks

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

func TestInitChecksTheTableSize(t *testing.T) {
	tests := []struct {
		n       int
		wantErr bool
	}{{2, true}, {3, false}, {10, false}, {11, true}}
	for _, tt := range tests {
		_, _, err := newTestGame().Init(players(tt.n), nil)
		if (err != nil) != tt.wantErr {
			t.Errorf("%d players: err %v", tt.n, err)
		}
	}
}

func TestInitRefusesBadOptions(t *testing.T) {
	if _, _, err := newTestGame().Init(players(3), []byte(`{"poolSize": "lots"}`)); err == nil {
		t.Error("garbage options were accepted")
	}
}

func TestAWholeMatch(t *testing.T) {
	g, st := start(t, 4, "")
	if st.phase != phaseIntro || len(st.prompts) != 2 {
		t.Fatalf("starts in %s with %d prompts", st.phase, len(st.prompts))
	}
	cats := []pb.Category{pb.Category_CATEGORY_INTERVIEW, pb.Category_CATEGORY_OFFICE, pb.Category_CATEGORY_PITCH}
	seenPrompts := make(map[string]bool)
	for r := range rounds {
		if got := wireCategory(st.category()); got != cats[r] {
			t.Errorf("round %d is %v", r+1, got)
		}
		for _, id := range st.prompts {
			if seenPrompts[id] {
				t.Errorf("prompt %s came up twice", id)
			}
			seenPrompts[id] = true
		}
		st = playRound(t, g, st, firstOther)
		if st.round != r {
			t.Fatalf("standings of round %d, want %d", st.round, r)
		}
		st, _ = expire(t, g, st)
	}
	if st.phase != phaseFinal {
		t.Fatalf("ended in %s", st.phase)
	}
	// Two prompts a round, four answers each.
	if len(st.history) != rounds*2*4 {
		t.Errorf("%d answers in the history", len(st.history))
	}
	_, effects := endPhase(st)
	if effects != nil {
		t.Error("the final screen moved on by itself")
	}
	_, effects = host(t, g, st, finishMsg, time.Time{})
	if len(effects) != 1 || effects[0] != (game.EndGame{Reason: "finished"}) {
		t.Errorf("Finish gave %v", effects)
	}
}

func TestTheWarmUp(t *testing.T) {
	g, st := start(t, 3, "")
	st, effects := expire(t, g, st)
	if st.phase != phaseWarmup {
		t.Fatalf("in %s", st.phase)
	}
	// Each player gets their own two icebreakers, privately.
	yw := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourWarmup() != nil })
	if yw == nil || len(yw.GetYourWarmup().GetPrompts()) != warmupsEach {
		t.Fatalf("p1's warm-up: %v", yw)
	}
	var all []string
	for _, p := range st.present {
		all = append(all, st.warmups[p]...)
	}
	slices.Sort(all)
	if len(slices.Compact(all)) != len(st.present)*warmupsEach {
		t.Errorf("icebreakers were repeated: %v", all)
	}

	tests := []struct {
		name  string
		index int
		text  string
		code  string
	}{
		{"too few words", 0, "only four words here", codeTooFewWords},
		{"punctuation is not words", 0, "one two three four ! ? ...", codeTooFewWords},
		{"empty", 0, "   ", codeTextEmpty},
		{"too long", 0, strings.Repeat("abcdefg ", 20), codeTextTooLong},
		{"too many words", 0, strings.Repeat("a ", 31), codeTooManyWords},
		{"no such icebreaker", 2, "one two three four five", codeNoSuchPrompt},
		{"negative index", -1, "one two three four five", codeNoSuchPrompt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refused(t, g, st, "p1", warmupMsg(tt.index, tt.text), tt.code)
		})
	}

	st, effects = act(t, g, st, "p1", warmupMsg(0, "  My cat  hates   Mondays a lot "))
	if got := st.responses[responseKey{"p1", 0}]; got != "My cat hates Mondays a lot" {
		t.Errorf("stored %q", got)
	}
	if _, kept := clock(effects); !kept {
		t.Error("one answer in restarted the warm-up clock")
	}
	refused(t, g, st, "p1", warmupMsg(0, "one two three four five"), codeAlreadyDone)
	refused(t, g, st, "nobody", warmupMsg(0, "one two three four five"), codeNotPlaying)

	st = warmupAll(t, g, st)
	if !st.allDone() {
		t.Fatal("everyone answered but the warm-up is not done")
	}
}

func TestThePoolIsMostlyOtherPeoplesWords(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAnswer(t, g, st)
	for _, p := range st.present {
		pool := st.pools[p]
		if len(pool) != defaultPoolSize {
			t.Errorf("%s holds %d tiles", p, len(pool))
		}
		for _, id := range pool {
			if st.tiles[id].source == p {
				t.Errorf("%s was dealt their own word %q with others' left", p, st.tiles[id].text)
			}
		}
	}
	if len(st.helpers) == 0 {
		t.Error("no helper words")
	}
}

func TestPoolsAndBallotsKeepSecrets(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	st = warmupAll(t, g, st)
	st, _ = expire(t, g, st) // → pool
	st, effects := expire(t, g, st)
	yp := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourPool() != nil }).GetYourPool()
	for _, tl := range yp.GetTiles() {
		if tl.GetSourceId() != "" {
			t.Errorf("a pool tile says it is %s's", tl.GetSourceId())
		}
	}
	st = answerAll(t, g, st)
	_, effects = expire(t, g, st)
	vp := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetVotePhase() != nil }).GetVotePhase()
	b, _ := protojson.Marshal(vp)
	for _, p := range st.present {
		if strings.Contains(string(b), `"`+p+`"`) {
			t.Errorf("the ballot names %s: %s", p, b)
		}
	}
}

func TestNamedAnswersShowTheirAuthors(t *testing.T) {
	g, st := start(t, 3, `{"namedAnswers": true}`)
	st = toAnswer(t, g, st)
	st = answerAll(t, g, st)
	_, effects := expire(t, g, st)
	vp := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetVotePhase() != nil }).GetVotePhase()
	for _, a := range vp.GetAnswers() {
		if a.GetAuthorId() == "" {
			t.Errorf("answer %s has no author", a.GetId())
		}
	}
}

func TestBuildingAnAnswer(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAnswer(t, g, st)
	pool := st.pools["p1"]
	other := st.pools["p2"]
	var notMine string
	for _, id := range other {
		if !slices.Contains(pool, id) {
			notMine = id
			break
		}
	}
	h := st.helpers

	tests := []struct {
		name string
		msg  *pb.WordworksClientMessage
		code string
	}{
		{"too few tiles", answerMsg(pool[0]), codeTooFewTiles},
		{"too many tiles", answerMsg(append(slices.Clone(pool[:18]), h[0])...), codeTooManyTiles},
		{"the same tile twice", answerMsg(pool[0], pool[0]), codeDuplicateTile},
		{"someone else's tile", answerMsg(pool[0], notMine), codeNotYourTile},
		{"a made-up tile", answerMsg(pool[0], "w9999"), codeNotYourTile},
		{"helpers alone", answerMsg(h[0], h[1]), codeOnlyHelpers},
		{"too many helpers", answerMsg(pool[0], h[0], h[1], h[2], h[3], h[4]), codeTooManyHelpers},
		{"a draft with a stranger's tile", draftMsg(notMine), codeNotYourTile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { refused(t, g, st, "p1", tt.msg, tt.code) })
	}

	// A short draft is fine, and comes back to its player alone.
	st, effects := act(t, g, st, "p1", draftMsg(pool[0]))
	yd := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourDraft() != nil })
	if yd == nil || !slices.Equal(yd.GetYourDraft().GetTileIds(), []string{pool[0]}) {
		t.Errorf("draft echo %v", yd)
	}
	if len(msgs(effects, "")) != 0 {
		t.Error("a draft was broadcast")
	}
	if _, kept := clock(effects); !kept {
		t.Error("a draft restarted the clock")
	}

	ids := []string{pool[2], h[0], pool[1], h[len(h)-1]}
	st, effects = act(t, g, st, "p1", answerMsg(ids...))
	ya := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourAnswer() != nil }).GetYourAnswer()
	want := joinTiles(st.tileTexts(ids), "en")
	if ya.GetText() != want || !slices.Equal(ya.GetTileIds(), ids) {
		t.Errorf("answer %q %v, want %q", ya.GetText(), ya.GetTileIds(), want)
	}
	refused(t, g, st, "p1", answerMsg(ids...), codeAlreadyDone)
	refused(t, g, st, "p1", draftMsg(pool[0]), codeAlreadyDone)
}

func TestTheClockSubmitsADraft(t *testing.T) {
	tests := []struct {
		name    string
		options string
		draft   int // tiles in p1's draft
		want    bool
	}{
		{"a valid draft is submitted", "", 3, true},
		{"a draft too short is not", "", 1, false},
		{"nothing is, with auto-submit off", `{"noAutoSubmit": true}`, 3, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, st := start(t, 3, tt.options)
			st = toAnswer(t, g, st)
			st, _ = act(t, g, st, "p1", draftMsg(st.pools["p1"][:tt.draft]...))
			st, _ = act(t, g, st, "p2", answerMsg(st.pools["p2"][:2]...))
			st, _ = act(t, g, st, "p3", answerMsg(st.pools["p3"][:2]...))
			st, _ = expire(t, g, st)
			a, ok := st.answers["p1"]
			if ok != tt.want || (ok && !a.auto) {
				t.Errorf("p1's answer: %v (auto %v), want one: %v", ok, a.auto, tt.want)
			}
		})
	}
}

func TestTilesCanBeUsedUp(t *testing.T) {
	tests := []struct {
		name    string
		options string
		spent   bool
	}{
		{"by default a tile comes back for the next prompt", "", false},
		{"consumed, it does not", `{"consumeTiles": true}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, st := start(t, 3, tt.options)
			st = toAnswer(t, g, st)
			used := []string{st.pools["p1"][0], st.pools["p1"][1], st.helpers[0]}
			st, _ = act(t, g, st, "p1", answerMsg(used...))
			st = playPrompt(t, g, st, firstOther)
			st, effects := expire(t, g, st) // → the second prompt
			if st.phase != phaseAnswer || st.prompt != 1 {
				t.Fatalf("at %s prompt %d", st.phase, st.prompt)
			}
			yp := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourPool() != nil }).GetYourPool()
			if got := len(yp.GetSpentIds()) == 2; got != tt.spent {
				t.Errorf("spent %v", yp.GetSpentIds())
			}
			ev := game.Event{PlayerID: "p1", Data: encode(t, answerMsg(used...))}
			_, _, err := g.Advance(st, ev)
			if got := rejectCode(err); (got == codeTileSpent) != tt.spent {
				t.Errorf("reusing the tiles: %q", got)
			}
		})
	}
}

func TestVoting(t *testing.T) {
	g, st := start(t, 4, "")
	st = toAnswer(t, g, st)
	st = answerAll(t, g, st)
	st, effects := expire(t, g, st)
	if st.phase != phaseVote || len(st.order) != 4 {
		t.Fatalf("%s with %d answers", st.phase, len(st.order))
	}
	yb := find(msgs(effects, "p1"), func(m *pb.WordworksServerMessage) bool { return m.GetYourBallot() != nil }).GetYourBallot()
	if yb.GetOwnAnswerId() != letterOf(st, "p1") {
		t.Errorf("ballot says own is %q", yb.GetOwnAnswerId())
	}

	refused(t, g, st, "p1", voteMsg(letterOf(st, "p1")), codeOwnAnswer)
	refused(t, g, st, "p1", voteMsg("Z"), codeNoSuchAnswer)
	refused(t, g, st, "nobody", voteMsg("A"), codeCannotVote)
	st, effects = act(t, g, st, "p1", voteMsg(letterOf(st, "p2")))
	vp := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetVoteProgress() != nil }).GetVoteProgress()
	if vp.GetVoted() != 1 || vp.GetTotal() != 4 {
		t.Errorf("progress %v", vp)
	}
	// Changing is not allowed by default; neither is voting twice.
	refused(t, g, st, "p1", voteMsg(letterOf(st, "p3")), codeAlreadyVoted)
	refused(t, g, st, "p1", voteMsg(letterOf(st, "p2")), codeAlreadyVoted)
}

func TestVoteChanges(t *testing.T) {
	g, st := start(t, 3, `{"voteChanges": true}`)
	st = toAnswer(t, g, st)
	st = answerAll(t, g, st)
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p1", voteMsg(letterOf(st, "p2")))
	st, _ = act(t, g, st, "p1", voteMsg(letterOf(st, "p3")))
	if st.votes["p1"] != letterOf(st, "p3") {
		t.Errorf("vote is %q", st.votes["p1"])
	}
	refused(t, g, st, "p1", voteMsg(letterOf(st, "p3")), codeAlreadyVoted)
	st = voteAll(t, g, st, func(st *state, v string) string {
		if v == "p1" {
			return ""
		}
		return firstOther(st, v)
	})
	st, _ = expire(t, g, st)
	if st.answers["p3"].votes < 1 || slices.Contains(st.answers["p2"].voters, "p1") {
		t.Error("the changed vote did not count as changed")
	}
}

func TestAPromptWithOneAnswerSkipsTheVote(t *testing.T) {
	g, st := start(t, 3, `{"noAutoSubmit": true}`)
	st = toAnswer(t, g, st)
	st, _ = act(t, g, st, "p1", answerMsg(st.pools["p1"][:2]...))
	st, effects := expire(t, g, st)
	if st.phase != phaseResults || !st.skipped {
		t.Fatalf("in %s, skipped %v", st.phase, st.skipped)
	}
	pr := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetPromptResults() != nil }).GetPromptResults()
	if !pr.GetVoteSkipped() || len(pr.GetResults()) != 1 || len(pr.GetLedger()) != 0 {
		t.Errorf("results %v", pr)
	}
}

func TestNobodyAnsweringStillMovesOn(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st) // → warmup, nobody writes
	st, _ = expire(t, g, st) // → pool: house words only
	for _, p := range st.present {
		if n := len(st.pools[p]); n != st.opts.poolFloor() {
			t.Errorf("%s got %d house tiles", p, n)
		}
	}
	st, _ = expire(t, g, st) // → answer
	st, _ = expire(t, g, st) // nobody answers → results
	if st.phase != phaseResults || len(st.results) != 0 {
		t.Fatalf("in %s with %d results", st.phase, len(st.results))
	}
}

func TestResultsRevealEverything(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAnswer(t, g, st)
	// p1 builds from p2's and p3's words; everyone votes for p1 if they can.
	var p1 []string
	for _, id := range st.pools["p1"] {
		if src := st.tiles[id].source; src == "p2" || src == "p3" {
			p1 = append(p1, id)
		}
		if len(p1) == 4 {
			break
		}
	}
	st, _ = act(t, g, st, "p1", answerMsg(p1...))
	st = answerAll(t, g, st)
	st, _ = expire(t, g, st)
	st = voteAll(t, g, st, func(st *state, v string) string {
		if v == "p1" {
			return firstOther(st, v)
		}
		return letterOf(st, "p1")
	})
	st, effects := expire(t, g, st)
	pr := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetPromptResults() != nil }).GetPromptResults()
	last := pr.GetResults()[len(pr.GetResults())-1]
	if last.GetAuthorId() != "p1" || !last.GetWinner() || last.GetVotes() != 2 {
		t.Fatalf("the reveal does not end on p1's win: %v", last)
	}
	// 2 votes + 3 win; the team bonus needs three other players' words.
	if last.GetAuthorPoints() != 5 || last.GetTeamBonus() {
		t.Errorf("p1 earned %d (team %v)", last.GetAuthorPoints(), last.GetTeamBonus())
	}
	for _, tl := range last.GetAnswer().GetTiles() {
		if tl.GetSourceId() == "" {
			t.Errorf("tile %s has no owner in the results", tl.GetId())
		}
	}
	for _, c := range last.GetContributions() {
		if c.GetPoints() != 2 {
			t.Errorf("%s earned %d for words used in 2 voted answers", c.GetPlayerId(), c.GetPoints())
		}
	}
	if !slices.Equal(last.GetVoterIds(), []string{"p2", "p3"}) {
		t.Errorf("voters %v", last.GetVoterIds())
	}
}

func TestPauseAndResume(t *testing.T) {
	g, st := start(t, 3, "")
	t0 := time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
	// Open the warm-up at t0, so its clock is known to run out at t0 + 92s.
	next, _, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: st.tag()}, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	st = next.(*state)

	// 30 seconds in, the host pauses.
	st, effects := host(t, g, st, pauseMsg, t0.Add(30*time.Second))
	if timer, kept := clock(effects); timer != nil || kept {
		t.Error("pausing left a clock running")
	}
	p := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetPaused() != nil })
	if p == nil || p.GetPaused().GetSeconds() != 62 {
		t.Errorf("paused with %v left, want 62s", p)
	}
	refused(t, g, st, "screen", pauseMsg, codeAlreadyPaused)
	// Nothing can be handed in while it is stopped.
	refused(t, g, st, "p1", warmupMsg(0, "one two three four five"), codePaused)
	// A stale clock firing changes nothing.
	same, _, _ := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: st.tag()}})
	if same.(*state).phase != phaseWarmup {
		t.Error("a clock fired through the pause")
	}

	// Ten minutes later it resumes with the 62 seconds it had.
	st, effects = host(t, g, st, resumeMsg, t0.Add(10*time.Minute))
	timer, _ := clock(effects)
	if timer == nil || timer.After != 62*time.Second {
		t.Fatalf("resumed with %v", timer)
	}
	if r := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetResumed() != nil }); r.GetResumed().GetSeconds() != 62 {
		t.Errorf("resumed message %v", r)
	}
	refused(t, g, st, "screen", resumeMsg, codeNotPaused)
	if timer.Tag != st.tag() {
		t.Error("the resumed clock's tag is not the phase's")
	}
	st = warmupAll(t, g, st)
	if !st.allDone() {
		t.Error("answers were not taken after resuming")
	}
}

func TestPausingWithAnUnknownDeadlineGivesTheWholeClock(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st) // a timer event with no time on it
	st, effects := host(t, g, st, pauseMsg, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if p := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetPaused() != nil }); p.GetPaused().GetSeconds() != defaultWarmupSeconds {
		t.Errorf("paused with %v", p)
	}
}

func TestNextWorksThroughAPause(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = host(t, g, st, pauseMsg, time.Time{})
	st, effects := host(t, g, st, nextMsg, time.Time{})
	if st.phase != phaseWarmup || st.paused {
		t.Errorf("in %s, paused %v", st.phase, st.paused)
	}
	if timer, _ := clock(effects); timer == nil {
		t.Error("the next phase has no clock")
	}
}

func TestRestartingARoundTakesItsPointsBack(t *testing.T) {
	g, st := start(t, 3, "")
	st = playRound(t, g, st, firstOther)
	st, _ = expire(t, g, st) // → round 2
	kept := totals(st.ledger)
	firstPrompts := slices.Clone(st.prompts)

	st = toAnswer(t, g, st)
	st = playPrompt(t, g, st, firstOther)
	if totals(st.ledger) == kept {
		t.Fatal("round 2's first prompt paid nothing")
	}
	st, effects := host(t, g, st, restartMsg, time.Time{})
	if st.phase != phaseIntro || st.round != 1 || st.roundRestarts != 1 {
		t.Fatalf("restarted into %s round %d (%d restarts)", st.phase, st.round, st.roundRestarts)
	}
	if totals(st.ledger) != kept {
		t.Errorf("after the restart the ledger is %s, want round 1's %s", totals(st.ledger), kept)
	}
	for _, a := range st.history {
		if a.round == 1 {
			t.Error("round 2's answers are still in the history")
		}
	}
	for _, id := range st.prompts {
		if slices.Contains(firstPrompts, id) {
			t.Errorf("the restarted round asks %s again", id)
		}
	}
	ri := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
	if ri.GetRestarts() != 1 || ri.GetRound() != 2 {
		t.Errorf("intro %v", ri)
	}
}

func TestHostControlsAreTheHosts(t *testing.T) {
	_, st := start(t, 3, "")
	g := newTestGame()
	for _, msg := range []*pb.WordworksClientMessage{nextMsg, pauseMsg, resumeMsg, restartMsg, endMsg, finishMsg} {
		refused(t, g, st, "p1", msg, codeNotHost)
	}
}

func TestEndingEarlyKeepsThePointsScored(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAnswer(t, g, st)
	st = playPrompt(t, g, st, firstOther)
	paid := totals(st.ledger)
	st, _ = expire(t, g, st) // → the second prompt, left unfinished
	st = answerAll(t, g, st)
	st, effects := host(t, g, st, endMsg, time.Time{})
	if st.phase != phaseFinal || !st.endedEarly {
		t.Fatalf("in %s", st.phase)
	}
	if totals(st.ledger) != paid {
		t.Error("ending early changed the points")
	}
	fr := find(msgs(effects, ""), func(m *pb.WordworksServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
	if !fr.GetEndedEarly() || len(fr.GetStandings()) != 3 {
		t.Errorf("final %v", fr)
	}
	refused(t, g, st, "screen", endMsg, codeMatchOver)
	refused(t, g, st, "screen", nextMsg, codeMatchOver)
	refused(t, g, st, "screen", restartMsg, codeMatchOver)
}

func TestFinishOnlyFromTheFinalScreen(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "screen", finishMsg, codeNotOver)
}

func TestLateAndStaleEvents(t *testing.T) {
	g, st := start(t, 3, "")
	refused(t, g, st, "p1", warmupMsg(0, "one two three four five"), codeTooLate)
	refused(t, g, st, "p1", voteMsg("A"), codeTooLate)
	refused(t, g, st, "p1", answerMsg("w1", "w2"), codeTooLate)
	// A clock from a phase already over leaves the match where it is.
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: "r0.0:p0:vote:0"}})
	if err != nil || next.(*state).phase != phaseIntro {
		t.Errorf("a stale clock: %v %v", err, next.(*state).phase)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale clock stopped the real one")
	}
	if _, _, err := g.Advance(st, game.Event{PlayerID: "p1", Data: []byte("not json")}); err == nil || rejectCode(err) != "<other>" {
		t.Errorf("garbage was %v", err)
	}
}

func TestTheSameSeedPlaysTheSameMatch(t *testing.T) {
	play := func() string {
		g, st := start(t, 4, "")
		st = toAnswer(t, g, st)
		st = playPrompt(t, g, st, firstOther)
		return fmt.Sprint(st.pools, st.order, totals(st.ledger))
	}
	if play() != play() {
		t.Error("two identical matches played differently")
	}
}

func TestFrenchMatchesAreInFrench(t *testing.T) {
	g := newTestGame()
	ps := players(3)
	for i := range ps {
		ps[i].Locale = "fr-CA"
	}
	s, _, err := g.Init(ps, nil)
	if err != nil {
		t.Fatal(err)
	}
	st := s.(*state)
	st = toAnswer(t, g, st)
	if st.locale != "fr" || !slices.Contains(st.tileTexts(st.helpers), "et") {
		t.Errorf("locale %s, helpers %v", st.locale, st.tileTexts(st.helpers))
	}
}
