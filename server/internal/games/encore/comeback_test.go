package encore

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// The rules added from the Comeback Club spec: the accusation round, Double
// Vote, the finale vote, the victory speech and the host's prompt swap.

// playTo autoplays a season until round (0-based) reaches phase p.
func playTo(t *testing.T, g *Game, st *state, round int, p phase) *state {
	t.Helper()
	rec := &recorder{}
	for st.round < round || st.phase != p {
		st = autoplay(t, g, st, p, rec)
		if st.phase == phaseFinal {
			t.Fatalf("never reached round %d %s", round+1, p)
		}
		if st.round < round || st.phase != p {
			st, _ = expire(t, g, st)
		}
	}
	return st
}

func TestTheAccusationRound(t *testing.T) {
	g, st, _ := start(t, 4, "")
	st = playTo(t, g, st, 3, phaseWrite)
	if !st.accusation() {
		t.Fatalf("round 4 is %v", season[st.round].kind)
	}

	refused(t, g, st, "p1", answerMsg("nobody in particular"), codeTargetNeeded)
	refused(t, g, st, "p1", accuseMsg("I did it", "p1"), codeBadTarget)
	refused(t, g, st, "p1", accuseMsg("a ghost did it", "nobody"), codeBadTarget)

	st, effects := act(t, g, st, "p1", accuseMsg("ate the cake", "p2"))
	if ya := sent(effects, "p1")[0].GetYourAnswer(); ya.GetText() != "ate the cake" || ya.GetTargetId() != "p2" {
		t.Errorf("YourAnswer %v", ya)
	}
	// Changing your mind changes the target too.
	st, _ = act(t, g, st, "p1", accuseMsg("ate the cake", "p3"))
	st, _ = act(t, g, st, "p2", accuseMsg("hid the remote", "p1"))
	// p3 and p4 write nothing.

	st, effects = expire(t, g, st) // → answers
	ap := sent(effects, "")[0].GetAnswersPhase()
	targets := make(map[string]string)
	for _, a := range ap.GetAnswers() {
		targets[a.GetAuthorId()] = a.GetTargetId()
	}
	want := map[string]string{"p1": "p3", "p2": "p1", "p3": "", "p4": ""}
	if !maps.Equal(targets, want) {
		t.Errorf("author → target %v, want %v", targets, want)
	}
}

// TestDoubleVote: it needs no target, so the advantage phase is skipped, and
// the holder's ballot counts twice, in the runoff too.
func TestDoubleVote(t *testing.T) {
	g, st := begin(t, 4)
	st.advantages = slices.Clone(st.advantages)
	st.advantages[0] = pb.Advantage_ADVANTAGE_DOUBLE_VOTE
	st, _ = playChallenge(t, g, st, allWrite(st), map[string]string{"p2": "p1", "p3": "p1", "p4": "p1", "p1": "p2"})

	st, effects := expire(t, g, st) // the result → straight to the vote
	if st.phase != phaseElimVote {
		t.Fatalf("Double Vote went to %s, not the vote", st.phase)
	}
	ev := sent(effects, "")[0].GetEliminationVotePhase()
	if len(ev.GetPlays()) != 1 || ev.GetPlays()[0].GetTargetId() != "p1" || ev.GetPlays()[0].GetAdvantage() != pb.Advantage_ADVANTAGE_DOUBLE_VOTE {
		t.Fatalf("plays %v", ev.GetPlays())
	}

	// p3 and p4 two each (p1's vote is worth two), p2 one: a runoff.
	st, effects = elimVotes(t, g, st, map[string]string{"p1": "p3", "p2": "p4", "p3": "p4", "p4": "p2"})
	ev = sent(effects, "")[0].GetEliminationVotePhase()
	if !ev.GetRunoff() || !slices.Equal(ev.GetCandidateIds(), []string{"p3", "p4"}) {
		t.Fatalf("after the first vote: %v", ev)
	}
	// Two plain votes each way, but p1's still counts twice: 3 to 2.
	st, effects = elimVotes(t, g, st, map[string]string{"p1": "p3", "p2": "p4", "p3": "p4", "p4": "p3"})
	er := sent(effects, "")[0].GetEliminationResult()
	if er.GetEliminatedId() != "p3" || er.GetDrawn() {
		t.Fatalf("result %v", er)
	}
	// The tallies show p1's ballot as the two votes it was.
	if tl := er.GetTallies(); tl[0].GetVotes() != 2 || tl[1].GetVotes() != 2 {
		t.Errorf("first tallies %v", tl)
	}
	if rt := er.GetRunoffTallies(); rt[0].GetPlayerId() != "p3" || rt[0].GetVotes() != 3 {
		t.Errorf("runoff tallies %v", rt)
	}
}

func TestTheFinaleVote(t *testing.T) {
	g, st, _ := start(t, 4, "")
	rec := &recorder{}
	st = autoplay(t, g, st, phaseFinaleVote, rec)
	if st.phase != phaseFinaleVote || st.round != len(season)-1 {
		t.Fatalf("got to %s in round %d", st.phase, st.round+1)
	}
	var fv *pb.FinaleVotePhase
	for _, m := range sent(rec.effects, "") {
		if m.GetFinaleVotePhase() != nil {
			fv = m.GetFinaleVotePhase()
		}
	}
	if len(fv.GetContestants()) != 4 || fv.GetPointsPerVote() != int32(scoring.finaleVote) {
		t.Fatalf("finale vote opened with %v", fv)
	}

	before := maps.Clone(st.scores)
	refused(t, g, st, "p1", finaleMsg("p1"), codeOwnVote)
	refused(t, g, st, "p1", finaleMsg("nobody"), codeNoSuchCandidate)
	refused(t, g, st, "p1", elimMsg("p2"), codeTooLate)
	st, effects := act(t, g, st, "p1", finaleMsg("p2"))
	if got := sent(effects, "p1")[0].GetYourFinaleVote().GetPlayerId(); got != "p2" {
		t.Errorf("YourFinaleVote %q", got)
	}
	refused(t, g, st, "p1", finaleMsg("p3"), codeAlreadyDone)
	st, _ = act(t, g, st, "p2", finaleMsg("p1"))
	st, _ = act(t, g, st, "p3", finaleMsg("p2"))
	st, effects = act(t, g, st, "p4", finaleMsg("p2"))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("all voted: clock = %v", tm)
	}

	st, effects = expire(t, g, st) // → final
	if st.phase != phaseFinal {
		t.Fatalf("after the finale vote: %s", st.phase)
	}
	fr := sent(effects, "")[0].GetFinalResult()
	got := fr.GetFinaleVotes()
	if len(got) != 2 || got[0].GetPlayerId() != "p2" || got[0].GetVotes() != 3 || got[1].GetPlayerId() != "p1" || got[1].GetVotes() != 1 {
		t.Errorf("finale votes %v", got)
	}
	if st.scores["p2"] != before["p2"]+3*scoring.finaleVote || st.scores["p1"] != before["p1"]+scoring.finaleVote || st.scores["p3"] != before["p3"] {
		t.Errorf("scores went from %v to %v", before, st.scores)
	}
	news := scoreNewsFor(effects, "p2")
	if len(news) != 1 || news[0].GetReason() != pb.ScoreReason_SCORE_REASON_FINALE_VOTE || news[0].GetDelta() != int32(3*scoring.finaleVote) {
		t.Errorf("p2 was told %v", news)
	}
	if len(scoreNewsFor(effects, "p3")) != 0 {
		t.Error("p3 got no votes and was still told a score")
	}
}

// TestTheFinaleVoteWaitsOnlyOnThoseStillHere: someone leaving mid-vote is no
// longer waited on, and the vote ends once everyone left has voted.
func TestTheFinaleVoteWaitsOnlyOnThoseStillHere(t *testing.T) {
	g, st, _ := start(t, 5, "")
	st = autoplay(t, g, st, phaseFinaleVote, &recorder{})
	for _, id := range []string{"p1", "p2", "p3"} {
		st, _ = act(t, g, st, id, finaleMsg("p4"))
	}
	st, effects := leave(t, g, st, "p5")
	if tm, _ := clock(effects); tm != nil {
		t.Fatalf("ended with p4 still to vote: %v", tm)
	}
	refused(t, g, st, "p4", finaleMsg("p5"), codeNoSuchCandidate)
	st, effects = act(t, g, st, "p4", finaleMsg("p1"))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("everyone here voted: clock = %v", tm)
	}
}

func TestTheVictorySpeech(t *testing.T) {
	g, st := begin(t, 4)
	refused(t, g, st, "p1", speechMsg("too soon"), codeTooLate)

	// The host ends the season with p3 well ahead.
	st.scores = map[string]int{"p1": 5, "p2": 5, "p3": 9, "p4": 5}
	st, _ = host(t, g, st, endMsg)
	refused(t, g, st, "p1", speechMsg("I deserved it"), codeNotWinner)
	refused(t, g, st, "p3", speechMsg("   "), codeSpeechEmpty)
	refused(t, g, st, "p3", speechMsg(strings.Repeat("s", maxSpeechLength+1)), codeSpeechTooLong)

	next, effects, err := g.Advance(st, game.Event{PlayerID: "p3", Data: encode(t, speechMsg("  Thank you,   house  "))})
	if err != nil {
		t.Fatal(err)
	}
	vs := sent(effects, "")[0].GetVictorySpeech()
	if vs.GetPlayerId() != "p3" || vs.GetText() != "Thank you, house" {
		t.Errorf("speech %v", vs)
	}
	refused(t, g, next.(*state), "p3", speechMsg("encore!"), codeAlreadyDone)
	if len(st.speeches) != 0 {
		t.Error("the speech was written into the old state")
	}
}

func TestTheHostCanSwapThePrompt(t *testing.T) {
	g, st := begin(t, 4) // round one's intro
	refused(t, g, st, "p1", swapMsg, codeNotHost)

	first, firstTag := st.prompt, st.tag()
	st, effects := host(t, g, st, swapMsg)
	ri := sent(effects, "")[0].GetRoundIntro()
	if st.phase != phaseIntro || ri.GetPrompt() == first || ri.GetSwaps() != 1 || ri.GetRound() != 1 {
		t.Fatalf("after a swap: %s %v", st.phase, ri)
	}
	// The first intro's clock belongs to a prompt that is gone.
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: firstTag}})
	if _, kept := clock(effects); err != nil || next != game.State(st) || !kept {
		t.Errorf("the old intro's clock still counted: %v", err)
	}

	// Swapping while people write drops what they wrote.
	st, _ = expire(t, g, st) // → write
	st, _ = act(t, g, st, "p1", answerMsg("an answer to the old prompt"))
	st, _ = host(t, g, st, swapMsg)
	if st.phase != phaseIntro || len(st.drafts) != 0 {
		t.Fatalf("after a swap mid-write: %s, drafts %v", st.phase, st.drafts)
	}

	// Until every prompt for the round has been shown, never one twice.
	total := len(content.Prompts[season[0].key])
	for len(st.promptsUsed) < total {
		st, _ = host(t, g, st, swapMsg)
	}
	seen := make(map[int]bool)
	for _, i := range st.promptsUsed {
		if seen[i] {
			t.Fatalf("prompt %d came up twice: %v", i, st.promptsUsed)
		}
		seen[i] = true
	}
	if _, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, swapMsg)}); rejectCode(err) != codeNoMorePrompts {
		t.Errorf("with no prompts left: %v", err)
	}

	// And not once the answers are in.
	st, _ = expire(t, g, st) // → write
	st, _ = expire(t, g, st) // → answers
	if _, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, swapMsg)}); rejectCode(err) != codeTooLate {
		t.Errorf("swap during the answers: %v", err)
	}
}
