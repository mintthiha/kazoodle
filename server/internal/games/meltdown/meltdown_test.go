package meltdown

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

func TestTableSize(t *testing.T) {
	tests := []struct {
		n       int
		wantErr bool
	}{{2, true}, {3, false}, {12, false}, {13, true}}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d players", tt.n), func(t *testing.T) {
			_, _, err := newTestGame().Init(players(tt.n), nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("Init err = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

func TestReadOptions(t *testing.T) {
	tests := []struct {
		name string
		in   *pb.StartOptions
		want options
	}{
		{
			name: "zero value is the defaults",
			in:   &pb.StartOptions{},
			want: options{rounds: 4, pictureRound: true, answerSecs: 60, twistSecs: 75, voteSecs: 30},
		},
		{
			name: "three rounds, no picture round, family, own clocks",
			in: &pb.StartOptions{Rounds: 3, NoPictureRound: true, Content: pb.ContentFilter_CONTENT_FILTER_FAMILY,
				AnswerSeconds: 45, TwistSeconds: 90, VoteSeconds: 20},
			want: options{rounds: 3, family: true, answerSecs: 45, twistSecs: 90, voteSecs: 20},
		},
		{
			name: "out of range is clamped",
			in:   &pb.StartOptions{Rounds: 9, AnswerSeconds: 5, TwistSeconds: 999, VoteSeconds: 1},
			want: options{rounds: 4, pictureRound: true, answerSecs: 30, twistSecs: 150, voteSecs: 15},
		},
		{
			name: "too few rounds is three",
			in:   &pb.StartOptions{Rounds: 1},
			want: options{rounds: 3, pictureRound: true, answerSecs: 60, twistSecs: 75, voteSecs: 30},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readOptions(tt.in)
			// The durations follow from the seconds; compare those.
			want := tt.want
			want.answer = time.Duration(want.answerSecs) * time.Second
			want.twist = time.Duration(want.twistSecs) * time.Second
			want.vote = time.Duration(want.voteSecs) * time.Second
			want.pictureChoices = 2
			if got != want {
				t.Errorf("readOptions =\n%+v\nwant\n%+v", got, want)
			}
		})
	}
}

// TestATextRoundFromStartToFinish plays round one at four players through
// every phase, checking the rules and the messages on the way.
func TestATextRoundFromStartToFinish(t *testing.T) {
	g, st := start(t, 4, "")

	if st.phase != phaseIntro || !strings.HasPrefix(st.tag(), "r0:") {
		t.Fatalf("starts in %s", st.tag())
	}
	refused(t, g, st, "p1", answerMsg("too early"), codeTooLate)

	// ── answer: everyone gets a different question, privately ──
	st, effects := expire(t, g, st)
	if st.phase != phaseAnswer {
		t.Fatalf("intro led to %s", st.phase)
	}
	asked := map[string]bool{}
	for _, p := range st.present {
		yq := find(msgs(effects, p), func(m *pb.MeltdownServerMessage) bool { return m.GetYourQuestion() != nil })
		if yq == nil || yq.GetYourQuestion().GetText() == "" {
			t.Fatalf("%s got no question", p)
		}
		if asked[yq.GetYourQuestion().GetText()] {
			t.Errorf("two players were asked %q", yq.GetYourQuestion().GetText())
		}
		asked[yq.GetYourQuestion().GetText()] = true
	}
	if find(msgs(effects, ""), func(m *pb.MeltdownServerMessage) bool { return m.GetYourQuestion() != nil }) != nil {
		t.Error("a question was broadcast")
	}
	if tm, _ := clock(effects); tm == nil || tm.After != 62*time.Second {
		t.Errorf("answer clock = %v, want the 60s shown plus the 2s grace", tm)
	}

	refused(t, g, st, "p1", answerMsg("   "), codeTextEmpty)
	refused(t, g, st, "p1", answerMsg(strings.Repeat("x", maxAnswerLength+1)), codeTextTooLong)
	refused(t, g, st, "intruder", answerMsg("hi"), codeNotPlaying)

	st, effects = act(t, g, st, "p1", answerMsg("  I collect\nspoons "))
	if got := msgs(effects, "p1")[0].GetYourAnswer().GetText(); got != "I collect spoons" {
		t.Errorf("YourAnswer = %q", got)
	}
	if _, kept := clock(effects); !kept {
		t.Error("an answer restarted the phase clock")
	}
	refused(t, g, st, "p1", answerMsg("changed my mind"), codeAlreadyDone)

	for _, p := range []string{"p2", "p3", "p4"} {
		st, effects = act(t, g, st, p, answerMsg("answer of "+p))
	}
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("all in: clock = %v, want the settle pause", tm)
	}

	// ── shuffle: a derangement, recorded, and announced with no names ──
	st, effects = expire(t, g, st)
	if st.phase != phaseShuffle {
		t.Fatalf("answers led to %s", st.phase)
	}
	for author, e := range st.entries {
		if e.twister == "" || e.twister == author || e.scenario == "" {
			t.Errorf("%s's entry after the shuffle: %+v", author, e)
		}
	}
	if len(effects) != 2 || msgs(effects, "")[0].GetShufflePhase() == nil {
		t.Errorf("the shuffle sent %v", effects)
	}

	// ── twist: each player gets someone else's words ──
	st, effects = expire(t, g, st)
	if st.phase != phaseTwist {
		t.Fatalf("shuffle led to %s", st.phase)
	}
	for _, p := range st.present {
		yt := find(msgs(effects, p), func(m *pb.MeltdownServerMessage) bool { return m.GetYourTask() != nil }).GetYourTask()
		task, _ := st.taskOf(p)
		if yt.GetAnswer() != task.answer || yt.GetScenario().GetId() != task.scenario || yt.GetScenario().GetInstruction() == "" {
			t.Errorf("%s's task = %v, want %+v", p, yt, task)
		}
		if task.author == p {
			t.Errorf("%s was handed their own answer", p)
		}
	}
	twister := st.entries["p1"].twister
	sc, _ := scenarioByID(st.entries["p1"].scenario)
	refused(t, g, st, twister, twistMsg(strings.Repeat("y", sc.maxLength+1)), codeTextTooLong)
	st, _ = act(t, g, st, twister, twistMsg("#SpoonThief"))
	if st.entries["p1"].twist != "#SpoonThief" || st.entries["p1"].answer != "I collect spoons" {
		t.Errorf("the twist landed on %+v", st.entries["p1"])
	}
	refused(t, g, st, twister, twistMsg("again"), codeAlreadyDone)
	st = twistAll(t, g, st)

	// ── vote: anonymous posts; not your own ──
	st, effects = expire(t, g, st)
	if st.phase != phaseVote {
		t.Fatalf("twist led to %s", st.phase)
	}
	vp := msgs(effects, "")[0].GetVotePhase()
	if len(vp.GetPosts()) != 4 {
		t.Fatalf("%d posts, want 4", len(vp.GetPosts()))
	}
	for i, post := range vp.GetPosts() {
		if post.GetId() != string(rune('A'+i)) || post.GetAnswer() == "" || post.GetTwist() == "" {
			t.Errorf("post %d = %v", i, post)
		}
	}
	own := st.entries["p1"].post // made by p1's twister, from p1's words
	mine, _ := st.taskOf("p1")
	if yb := msgs(effects, "p1")[0].GetYourBallot(); yb.GetOwnPostId() != mine.post {
		t.Errorf("p1's ballot says own post %q, want %q", yb.GetOwnPostId(), mine.post)
	}
	refused(t, g, st, "p1", voteMsg(mine.post), codeOwnPost)
	refused(t, g, st, "p1", voteMsg("Q"), codeNoSuchPost)
	refused(t, g, st, "p1", answerMsg("late"), codeTooLate)

	// Everyone votes for the post made from p1's words, except its twister,
	// who can't, and votes for the first other.
	st, _ = act(t, g, st, "p1", voteMsg(own)) // your own words' post is allowed
	refused(t, g, st, "p1", voteMsg(own), codeAlreadyVoted)
	for _, p := range []string{"p2", "p3", "p4"} {
		if p == twister {
			st, _ = act(t, g, st, p, voteMsg(firstOther(st, p)))
		} else {
			st, _ = act(t, g, st, p, voteMsg(own))
		}
	}

	// ── results: three votes for #SpoonThief ──
	st, effects = expire(t, g, st)
	if st.phase != phaseResults {
		t.Fatalf("vote led to %s", st.phase)
	}
	rr := msgs(effects, "")[0].GetRoundResults()
	last := rr.GetResults()[len(rr.GetResults())-1]
	if last.GetPost().GetTwist() != "#SpoonThief" || last.GetVotes() != 3 || !last.GetBestBurn() {
		t.Errorf("the reveal does not end on the Best Burn: %v", last)
	}
	if last.GetAuthorId() != "p1" || last.GetTwisterId() != twister || last.GetQuestion() == "" {
		t.Errorf("credits = %v", last)
	}
	if last.GetTwisterPoints() != 3*100+150 || last.GetAuthorPoints() != 3*20+30 {
		t.Errorf("points = %d / %d", last.GetTwisterPoints(), last.GetAuthorPoints())
	}
	for i := 1; i < len(rr.GetResults()); i++ {
		if rr.GetResults()[i].GetVotes() < rr.GetResults()[i-1].GetVotes() {
			t.Errorf("results not fewest votes first: %v", rr.GetResults())
		}
	}
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.results+4*defaultTimings.resultsEach {
		t.Errorf("results clock = %v", tm)
	}

	// ── standings, then round two ──
	st, effects = expire(t, g, st)
	lb := msgs(effects, "")[0].GetLeaderboard()
	if lb.GetStandings()[0].GetPlayerId() != twister || lb.GetStandings()[0].GetDelta() < 450 {
		t.Errorf("leaderboard = %v", lb.GetStandings())
	}
	st, effects = expire(t, g, st)
	if st.round != 1 || st.phase != phaseIntro || msgs(effects, "")[0].GetRoundIntro().GetRound() != 2 {
		t.Fatalf("after standings: round %d %s", st.round, st.phase)
	}
}

// TestNothingSecretIsBroadcastBeforeTheReveal collects every broadcast of a
// round up to its results and checks none names a player alongside their
// words. Player ids appear in the roster and progress, which is fine; they
// must never appear in a post, a task or the vote.
func TestNothingSecretIsBroadcastBeforeTheReveal(t *testing.T) {
	g, st := start(t, 5, "")
	var seen []*pb.MeltdownServerMessage
	step := func(next *state, effects []game.Effect) *state {
		seen = append(seen, msgs(effects, "")...)
		return next
	}
	st = step(expire(t, g, st))
	for _, p := range st.present {
		st = step(act(t, g, st, p, answerMsg("words")))
	}
	st = step(expire(t, g, st))
	st = step(expire(t, g, st))
	for _, p := range st.present {
		st = step(act(t, g, st, p, twistMsg("context")))
	}
	st = step(expire(t, g, st))
	for _, p := range st.voters {
		st = step(act(t, g, st, p, voteMsg(firstOther(st, p))))
	}
	for _, m := range seen {
		switch m.GetBody().(type) {
		case *pb.MeltdownServerMessage_RoundIntro, *pb.MeltdownServerMessage_PhaseProgress:
			continue // names players, says nothing of what they wrote
		}
		js, _ := protojson.Marshal(m)
		for _, p := range st.roster {
			if strings.Contains(string(js), `"`+p+`"`) {
				t.Errorf("broadcast before the reveal names %s: %s", p, js)
			}
		}
	}
	_ = step(expire(t, g, st)) // and the results do name them
	if find(seen, func(m *pb.MeltdownServerMessage) bool { return m.GetRoundResults() != nil }) == nil {
		t.Error("no results")
	}
}

func TestAMissingAnswerGetsAFallback(t *testing.T) {
	g, st := start(t, 3, "")
	st, _ = expire(t, g, st)
	st, _ = act(t, g, st, "p1", answerMsg("mine"))
	st, _ = expire(t, g, st) // the answer clock runs out on p2 and p3

	fallbacks := map[string]bool{}
	for _, f := range fallbackAnswers {
		fallbacks[f.en] = true
	}
	if e := st.entries["p1"]; e.auto || e.answer != "mine" {
		t.Errorf("p1 = %+v", e)
	}
	for _, p := range []string{"p2", "p3"} {
		e := st.entries[p]
		if !e.auto || !fallbacks[e.answer] || e.twister == "" {
			t.Errorf("%s = %+v, want a fallback handed out", p, e)
		}
	}
	if st.entries["p2"].answer == st.entries["p3"].answer {
		t.Error("two players got the same fallback")
	}
}

func TestAMissingTwistDropsOnlyThatPost(t *testing.T) {
	g, st := start(t, 4, "")
	st, _ = expire(t, g, st)
	st = answerAll(t, g, st)
	st, _ = expire(t, g, st)
	st, _ = expire(t, g, st)
	lazy := st.present[0]
	for _, p := range st.present[1:] {
		st, _ = act(t, g, st, p, twistMsg("twist"))
	}
	st, effects := expire(t, g, st)
	if st.phase != phaseVote || len(msgs(effects, "")[0].GetVotePhase().GetPosts()) != 3 {
		t.Fatalf("phase %s with %d posts", st.phase, len(st.order))
	}
	// The player who made nothing has no own post and may vote for any.
	if yb := msgs(effects, lazy)[0].GetYourBallot(); yb.GetOwnPostId() != "" {
		t.Errorf("%s's ballot = %v", lazy, yb)
	}
}

func TestFewerThanTwoPostsSkipsTheVote(t *testing.T) {
	for _, twisted := range []int{0, 1} {
		t.Run(fmt.Sprintf("%d posts", twisted), func(t *testing.T) {
			g, st := start(t, 3, "")
			st, _ = expire(t, g, st)
			st = answerAll(t, g, st)
			st, _ = expire(t, g, st)
			st, _ = expire(t, g, st)
			for _, p := range st.present[:twisted] {
				st, _ = act(t, g, st, p, twistMsg("twist"))
			}
			st, effects := expire(t, g, st)
			if st.phase != phaseResults {
				t.Fatalf("twist led to %s, want results", st.phase)
			}
			if rr := msgs(effects, "")[0].GetRoundResults(); len(rr.GetResults()) != twisted {
				t.Errorf("%d results", len(rr.GetResults()))
			}
			if len(st.ledger) != 1 {
				t.Errorf("round not scored: ledger %v", st.ledger)
			}
		})
	}
}

func TestNobodyDoingAnythingStillEndsTheMatch(t *testing.T) {
	g, st := start(t, 3, "")
	for range 100 {
		if st.phase == phaseFinal {
			break
		}
		st, _ = expire(t, g, st)
	}
	if st.phase != phaseFinal || len(st.ledger) != defaultRounds {
		t.Fatalf("after timeouts only: %s with %d rounds scored", st.phase, len(st.ledger))
	}
}

func TestAStaleClockIsIgnored(t *testing.T) {
	g, st := start(t, 3, "")
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: "r0:vote"}})
	if err != nil || next != game.State(st) {
		t.Fatalf("a stale clock changed the state: %v", err)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale clock cancelled the real one")
	}
}

func TestHostControls(t *testing.T) {
	g, st := start(t, 3, "")
	host := func(st *state, msg *pb.MeltdownClientMessage, fromHost bool) (*state, []game.Effect, error) {
		next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, msg), FromHost: fromHost})
		return next.(*state), effects, err
	}

	if _, _, err := host(st, nextMsg, false); rejectCode(err) != codeNotHost {
		t.Errorf("a non-host's Next: %v", err)
	}
	if _, _, err := host(st, finishMsg, true); rejectCode(err) != codeNotOver {
		t.Errorf("Finish mid-match: %v", err)
	}
	st, _, err := host(st, nextMsg, true)
	if err != nil || st.phase != phaseAnswer {
		t.Fatalf("Next: %v, now %s", err, st.phase)
	}
	st, effects, err := host(st, endMsg, true)
	if err != nil || st.phase != phaseFinal {
		t.Fatalf("End: %v, now %s", err, st.phase)
	}
	if fr := msgs(effects, "")[0].GetFinalResult(); !fr.GetEndedEarly() {
		t.Errorf("final result = %v", fr)
	}
	if _, _, err := host(st, nextMsg, true); rejectCode(err) != codeMatchOver {
		t.Errorf("Next on the final screen: %v", err)
	}
	_, effects, err = host(st, finishMsg, true)
	if err != nil || len(effects) != 1 || effects[0] != (game.EndGame{Reason: "finished"}) {
		t.Errorf("Finish: %v %v", err, effects)
	}
}

func TestThePictureRound(t *testing.T) {
	g, st := start(t, 4, `{"rounds":3}`)
	for range 2 {
		st = playRound(t, g, st, firstOther)
		st, _ = expire(t, g, st)
	}
	if st.round != 2 || !st.isPicture() {
		t.Fatalf("round %d is not the picture round", st.round)
	}

	st, effects := expire(t, g, st)
	if st.phase != phasePick {
		t.Fatalf("the picture round opened %s", st.phase)
	}
	offered := map[string]bool{}
	for _, p := range st.present {
		yp := find(msgs(effects, p), func(m *pb.MeltdownServerMessage) bool { return m.GetYourPictures() != nil }).GetYourPictures()
		if len(yp.GetPictures()) != 2 {
			t.Fatalf("%s offered %v", p, yp)
		}
		for _, pic := range yp.GetPictures() {
			if offered[pic.GetId()] || len(pic.GetStickers()) == 0 {
				t.Errorf("picture %v offered twice or empty", pic)
			}
			offered[pic.GetId()] = true
		}
	}
	refused(t, g, st, "p1", pickMsg(st.offers["p2"][0]), codeNotOffered)
	st, _ = act(t, g, st, "p1", pickMsg(st.offers["p1"][1]))
	refused(t, g, st, "p1", pickMsg(st.offers["p1"][0]), codeAlreadyDone)
	st, _ = expire(t, g, st) // the others never pick: one is picked for them

	for _, p := range st.present {
		e := st.entries[p]
		if !slices.Contains(st.offers[p], e.picture) || e.auto != (p != "p1") {
			t.Errorf("%s's entry = %+v", p, e)
		}
	}
	st, _ = expire(t, g, st)
	task, _ := st.taskOf("p1")
	if sc, _ := scenarioByID(task.scenario); sc.platform != pb.Platform_PLATFORM_PHOTO || task.picture == "" {
		t.Errorf("p1's caption task = %+v", task)
	}
	st = twistAll(t, g, st)
	st, effects = expire(t, g, st)
	if post := msgs(effects, "")[0].GetVotePhase().GetPosts()[0]; post.GetPicture() == nil || post.GetAnswer() != "" {
		t.Errorf("a picture post = %v", post)
	}
	st = voteAll(t, g, st, firstOther)
	st, effects = expire(t, g, st)
	if rr := msgs(effects, "")[0].GetRoundResults(); rr.GetMultiplier() != 2 {
		t.Errorf("multiplier %d in the last round", rr.GetMultiplier())
	}
	st, _ = expire(t, g, st)
	st, _ = expire(t, g, st)
	if st.phase != phaseFinal {
		t.Errorf("after the last standings: %s", st.phase)
	}
}

func TestWithoutThePictureRoundEveryRoundIsText(t *testing.T) {
	g, st := start(t, 3, `{"noPictureRound":true}`)
	for round := range defaultRounds {
		st, _ = expire(t, g, st)
		if st.phase != phaseAnswer {
			t.Fatalf("round %d opened %s", round+1, st.phase)
		}
		st = timeOutRound(t, g, st)
	}
	if st.phase != phaseFinal {
		t.Errorf("ended in %s", st.phase)
	}
}

func TestFamilyMatchesAskNoEdgyQuestions(t *testing.T) {
	g, st := start(t, 12, `{"content":"CONTENT_FILTER_FAMILY","noPictureRound":true}`)
	for range defaultRounds {
		st, _ = expire(t, g, st)
		for _, id := range st.questions {
			if q, _ := questionByID(id); q.edgy {
				t.Errorf("family match asked %s", id)
			}
		}
		st = timeOutRound(t, g, st)
	}
}

func TestEveryQuestionInAMatchIsNew(t *testing.T) {
	g, st := start(t, 12, `{"noPictureRound":true}`)
	asked := map[string]bool{}
	for range defaultRounds {
		st, _ = expire(t, g, st)
		for _, id := range st.questions {
			if asked[id] {
				t.Errorf("%s asked twice in one match", id)
			}
			asked[id] = true
		}
		st = timeOutRound(t, g, st)
	}
}

func TestFrenchTablesPlayInFrench(t *testing.T) {
	ps := players(3)
	for i := range ps {
		ps[i].Locale = "fr-CA"
	}
	g := newTestGame()
	st, _, err := g.Init(ps, nil)
	if err != nil {
		t.Fatal(err)
	}
	next, effects := expire(t, g, st.(*state))
	q := msgs(effects, "p1")[0].GetYourQuestion().GetText()
	want, _ := questionByID(next.questions["p1"])
	if q != want.text.fr {
		t.Errorf("question %q, want French %q", q, want.text.fr)
	}
}

func TestLeaving(t *testing.T) {
	t.Run("the last one not done leaving ends the wait", func(t *testing.T) {
		g, st := start(t, 4, "")
		st, _ = expire(t, g, st)
		for _, p := range []string{"p1", "p2", "p3"} {
			st, _ = act(t, g, st, p, answerMsg("x"))
		}
		next, effects, err := g.Leave(st, "p4")
		if err != nil {
			t.Fatal(err)
		}
		if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
			t.Errorf("clock = %v, want the settle", tm)
		}
		st, _ = expire(t, g, next.(*state))
		if _, ok := st.entries["p4"]; ok || len(st.entries) != 3 {
			t.Errorf("entries after the shuffle: %v", st.entries)
		}
	})

	t.Run("an answer from someone who left is not handed out", func(t *testing.T) {
		g, st := start(t, 4, "")
		st, _ = expire(t, g, st)
		st, _ = act(t, g, st, "p4", answerMsg("bye"))
		next, _, _ := g.Leave(st, "p4")
		st, _ = expire(t, g, next.(*state))
		if _, ok := st.entries["p4"]; ok {
			t.Error("p4's answer was handed out")
		}
	})

	t.Run("a twister leaving keeps the round going", func(t *testing.T) {
		g, st := start(t, 4, "")
		st, _ = expire(t, g, st)
		st = answerAll(t, g, st)
		st, _ = expire(t, g, st)
		st, _ = expire(t, g, st)
		for _, p := range []string{"p1", "p2", "p3"} {
			st, _ = act(t, g, st, p, twistMsg("t"))
		}
		next, effects, _ := g.Leave(st, "p4")
		if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
			t.Errorf("clock = %v", tm)
		}
		st, _ = expire(t, g, next.(*state))
		if st.phase != phaseVote || len(st.order) != 3 || slices.Contains(st.voters, "p4") {
			t.Errorf("vote: %s, posts %v, voters %v", st.phase, st.order, st.voters)
		}
	})

	t.Run("a voter leaving keeps their vote and ends the wait", func(t *testing.T) {
		g, st := start(t, 5, "")
		st, _ = expire(t, g, st)
		st = answerAll(t, g, st)
		st, _ = expire(t, g, st)
		st, _ = expire(t, g, st)
		st = twistAll(t, g, st)
		st, _ = expire(t, g, st)
		for _, p := range []string{"p1", "p2", "p3", "p4"} {
			st, _ = act(t, g, st, p, voteMsg(firstOther(st, p)))
		}

		// p1 has voted: leaving keeps the vote, and p5 is still to vote.
		next, effects, _ := g.Leave(st, "p1")
		if _, kept := clock(effects); !kept {
			t.Error("a voter leaving restarted the clock")
		}
		if vp := msgs(effects, "")[0].GetVoteProgress(); vp.GetVoted() != 3 || vp.GetTotal() != 4 {
			t.Errorf("progress = %v", vp)
		}
		if len(next.(*state).votes) != 4 {
			t.Error("p1's vote was thrown away")
		}

		// p5 was the last one not to vote: leaving ends the wait.
		_, effects, _ = g.Leave(next, "p5")
		if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
			t.Errorf("clock = %v, want the settle", tm)
		}
	})

	t.Run("below three players the match ends", func(t *testing.T) {
		g, st := start(t, 3, "")
		st, _ = expire(t, g, st)
		next, effects, _ := g.Leave(st, "p2")
		if next.(*state).phase != phaseFinal || !msgs(effects, "")[0].GetFinalResult().GetEndedEarly() {
			t.Errorf("after leaving to two: %s", next.(*state).phase)
		}
	})

	t.Run("leaving twice, or after the end, changes nothing", func(t *testing.T) {
		g, st := start(t, 4, "")
		next, _, _ := g.Leave(st, "p4")
		again, effects, _ := g.Leave(next, "p4")
		if again != next {
			t.Error("a second leave changed the state")
		}
		if _, kept := clock(effects); !kept {
			t.Error("a second leave cancelled the clock")
		}
	})
}

// TestWholeMatches plays the default match to the end at each table size the
// spec asks for, and checks the final screen adds up.
func TestWholeMatches(t *testing.T) {
	for _, n := range []int{3, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			g, st := start(t, n, "")
			for round := range defaultRounds {
				st = playRound(t, g, st, firstOther)
				st, _ = expire(t, g, st)
				if round < defaultRounds-1 && st.phase != phaseIntro {
					t.Fatalf("after round %d: %s", round+1, st.phase)
				}
			}
			if st.phase != phaseFinal {
				t.Fatalf("ended in %s", st.phase)
			}
			fr := finalResult(st).GetFinalResult()
			if len(fr.GetStandings()) != n || len(fr.GetWinnerIds()) == 0 || fr.GetEndedEarly() {
				t.Errorf("final result: %d standings, winners %v", len(fr.GetStandings()), fr.GetWinnerIds())
			}
			// Every vote cast paid out: the points add up to the votes.
			total, want := 0, 0
			for _, s := range fr.GetStandings() {
				total += int(s.GetScore())
				if len(s.GetRoundPoints()) != defaultRounds {
					t.Errorf("%s has %d rounds of points", s.GetPlayerId(), len(s.GetRoundPoints()))
				}
			}
			for _, pts := range st.ledger {
				for _, v := range pts {
					want += v
				}
			}
			if total != want || total == 0 {
				t.Errorf("standings total %d, ledger total %d", total, want)
			}
			if fr.GetBestBurn() == nil || len(fr.GetGallery()) == 0 || len(fr.GetGallery()) > galleryMax {
				t.Errorf("best burn %v, gallery %d", fr.GetBestBurn(), len(fr.GetGallery()))
			}
		})
	}
}
