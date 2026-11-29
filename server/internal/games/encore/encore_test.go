package encore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

func TestTableSize(t *testing.T) {
	tests := []struct {
		n       int
		wantErr bool
	}{{3, true}, {4, false}, {9, false}, {10, true}}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d players", tt.n), func(t *testing.T) {
			_, _, err := newTestGame().Init(players(tt.n), nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("Init err = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

// TestCasting opens a season: everyone starts on five points, told only to
// them; casting offers details and looks; picks are checked and can be
// changed; anyone who picks nothing is cast anyway.
func TestCasting(t *testing.T) {
	g, st, effects := start(t, 4, "")
	if st.phase != phaseCasting {
		t.Fatalf("starts in %s", st.phase)
	}
	cp := sent(effects, "")[0].GetCastingPhase()
	if len(cp.GetTags()) != tagsOffered || len(cp.GetLooks()) != len(content.Looks) || len(cp.GetPlayerIds()) != 4 || cp.GetRounds() != 5 {
		t.Fatalf("casting offers %v", cp)
	}
	for _, id := range st.roster {
		ys := sent(effects, id)[0].GetYourScore()
		if ys.GetScore() != int32(scoring.start) || ys.GetReason() != pb.ScoreReason_SCORE_REASON_START {
			t.Errorf("%s starts on %v", id, ys)
		}
	}

	look := content.Looks[0].ID
	refused(t, g, st, "p1", profileMsg("  ", look), codeTagEmpty)
	refused(t, g, st, "p1", profileMsg(strings.Repeat("x", maxTagLength+1), look), codeTagTooLong)
	refused(t, g, st, "p1", profileMsg("Spy", "no-such-look"), codeNoSuchLook)
	refused(t, g, st, "intruder", profileMsg("Spy", look), codeNotPlaying)
	refused(t, g, st, "p1", answerMsg("too soon"), codeTooLate)

	st, _ = act(t, g, st, "p1", profileMsg("Spy", look))
	st, effects = act(t, g, st, "p1", profileMsg("  Retired   Spy ", content.Looks[1].ID))
	if yp := sent(effects, "p1")[0].GetYourProfile(); yp.GetTag() != "Retired Spy" || yp.GetLookId() != content.Looks[1].ID {
		t.Errorf("YourProfile = %v", yp)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a profile restarted the casting clock")
	}

	// Only p1 picked. The clock runs out and everyone is cast.
	st, effects = expire(t, g, st)
	cr := sent(effects, "")[0].GetCastReveal()
	if st.phase != phaseCast || len(cr.GetContestants()) != 4 {
		t.Fatalf("cast reveal: %s, %v", st.phase, cr)
	}
	for _, c := range cr.GetContestants() {
		// Everyone starts under the name they joined with.
		if c.GetName() != st.names[c.GetPlayerId()] || c.GetName() == "" || c.GetTag() == "" || c.GetLook() == "" ||
			c.GetVersion() != 1 || len(c.GetPreviousNames()) != 0 {
			t.Errorf("contestant %v", c)
		}
		if c.GetPlayerId() != "p1" && !slices.Contains(st.tagOffers, c.GetTag()) {
			t.Errorf("%s was given a detail that was not on offer: %q", c.GetPlayerId(), c.GetTag())
		}
	}
	if c := st.cast["p1"]; c.tag != "Retired Spy" || c.lookID != content.Looks[1].ID {
		t.Errorf("p1 was cast as %+v", c)
	}
}

func TestTheWritingClockFollowsThePace(t *testing.T) {
	tests := []struct {
		options string
		want    time.Duration
	}{
		{"", 60 * time.Second},
		{`{"pacePercent":150}`, 90 * time.Second},
		{`{"pacePercent":10}`, 30 * time.Second},    // clamped up to 50%
		{`{"pacePercent":1000}`, 120 * time.Second}, // clamped down to 200%
	}
	for _, tt := range tests {
		t.Run(tt.options, func(t *testing.T) {
			g, st, _ := start(t, 4, tt.options)
			st = autoplay(t, g, st, phaseWrite, &recorder{})
			if got := st.shown(); got != tt.want {
				t.Errorf("premiere writing clock = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestAWholeSeason plays every round at several table sizes and checks the
// promises the brief makes about a season as a whole.
func TestAWholeSeason(t *testing.T) {
	for _, n := range []int{4, 5, 9} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			g, st, effects := start(t, n, "")
			rec := &recorder{}
			rec.add(effects)
			st = autoplay(t, g, st, phaseFinal, rec)

			// Every recast name is new: no two contestants ever share one, and
			// nobody gets a name back they had before.
			seen := make(map[string]string) // lower-cased name → player
			for _, id := range st.roster {
				c := st.cast[id]
				for _, name := range append(slices.Clone(c.previous), c.name) {
					key := strings.ToLower(name)
					if owner, ok := seen[key]; ok && owner != id {
						t.Errorf("%s and %s both went by %q", owner, id, name)
					}
					seen[key] = id
				}
				if len(c.previous) != st.recasts[id] {
					t.Errorf("%s was recast %d times with %d earlier names", id, st.recasts[id], len(c.previous))
				}
			}

			// Five rounds, five eliminations, nobody actually gone.
			recasts := 0
			for _, r := range st.recasts {
				recasts += r
			}
			if recasts != len(season) || len(st.present) != n {
				t.Errorf("%d recasts and %d players at the end", recasts, len(st.present))
			}

			intros, reentries, finales := 0, 0, 0
			last := make(map[string]int32) // the last score each phone was told
			for _, e := range rec.effects {
				s, ok := e.(game.Send)
				if !ok {
					continue
				}
				m := s.Msg.(*pb.EncoreServerMessage)
				if len(s.To) == 0 {
					// Broadcasts: never a private message, and never a score
					// before the final result.
					switch m.GetBody().(type) {
					case *pb.EncoreServerMessage_YourScore, *pb.EncoreServerMessage_YourAdvantage,
						*pb.EncoreServerMessage_YourEntry, *pb.EncoreServerMessage_YourVote,
						*pb.EncoreServerMessage_YourEliminationVote, *pb.EncoreServerMessage_YourAnswer,
						*pb.EncoreServerMessage_YourFinaleVote:
						t.Fatalf("a private message was broadcast: %v", m)
					}
					intros += btoi(m.GetRoundIntro() != nil)
					reentries += btoi(m.GetReentry() != nil)
					finales += btoi(m.GetFinaleVotePhase() != nil)
					continue
				}
				if len(s.To) != 1 {
					t.Fatalf("a private message went to %v", s.To)
				}
				if ys := m.GetYourScore(); ys != nil {
					if ys.GetScore() < 0 {
						t.Errorf("%s was told a negative score", s.To[0])
					}
					last[s.To[0]] = ys.GetScore()
				}
			}
			if intros != len(season) || reentries != len(season) || finales != 1 {
				t.Errorf("%d intros, %d re-entries and %d finale votes", intros, reentries, finales)
			}

			fr := sent(enter(st), "")[0].GetFinalResult()
			if len(fr.GetStandings()) != n || len(fr.GetWinnerIds()) == 0 || len(fr.GetContestants()) != n || fr.GetEndedEarly() {
				t.Fatalf("final result %v", fr)
			}
			// Everyone voted in the finale, so the tallies add up to n.
			votes := 0
			for _, tl := range fr.GetFinaleVotes() {
				votes += int(tl.GetVotes())
			}
			if votes != n {
				t.Errorf("%d finale votes counted, want %d", votes, n)
			}
			for _, row := range fr.GetStandings() {
				// What each phone was last told is exactly its final score.
				if last[row.GetPlayerId()] != row.GetScore() {
					t.Errorf("%s was last told %d, final says %d", row.GetPlayerId(), last[row.GetPlayerId()], row.GetScore())
				}
			}
			// The last round is not the last word: the final result arrives
			// only after the fifth re-entry and the finale vote.
			if st.round != len(season)-1 {
				t.Errorf("ended in round %d", st.round+1)
			}
		})
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestTheRoundsComeInOrder checks each round is the challenge it should be,
// with a prompt of its own kind.
func TestTheRoundsComeInOrder(t *testing.T) {
	g, st, _ := start(t, 4, "")
	rec := &recorder{}
	st = autoplay(t, g, st, phaseFinal, rec)
	var kinds []pb.RoundKind
	for _, m := range sent(rec.effects, "") {
		if ri := m.GetRoundIntro(); ri != nil {
			kinds = append(kinds, ri.GetKind())
			if ri.GetPrompt() == "" || ri.GetMaxLength() == 0 {
				t.Errorf("round %d: %v", ri.GetRound(), ri)
			}
		}
	}
	want := []pb.RoundKind{
		pb.RoundKind_ROUND_KIND_PREMIERE, pb.RoundKind_ROUND_KIND_CONNECTIONS, pb.RoundKind_ROUND_KIND_ANONYMOUS,
		pb.RoundKind_ROUND_KIND_ACCUSATION, pb.RoundKind_ROUND_KIND_FINALE,
	}
	if !slices.Equal(kinds, want) {
		t.Errorf("rounds = %v", kinds)
	}
}

func TestTheConnectionsRoundPairsEveryone(t *testing.T) {
	for _, n := range []int{4, 5, 9} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			g, st, _ := start(t, n, "")
			rec := &recorder{}
			st = autoplay(t, g, st, phaseIntro, rec) // round 1
			st = autoplay(t, g, st, phaseWrite, rec)
			st = autoplay(t, g, st, phaseIntro, rec) // round 2
			var ri *pb.RoundIntro
			for _, m := range sent(rec.effects, "") {
				if m.GetRoundIntro() != nil {
					ri = m.GetRoundIntro()
				}
			}
			if ri.GetKind() != pb.RoundKind_ROUND_KIND_CONNECTIONS || !strings.Contains(ri.GetPrompt(), "{partner}") {
				t.Fatalf("round 2 is %v", ri)
			}
			writers, partners := map[string]bool{}, map[string]bool{}
			for _, p := range ri.GetPairs() {
				if p.GetPlayerId() == p.GetPartnerId() || writers[p.GetPlayerId()] || partners[p.GetPartnerId()] {
					t.Errorf("bad pairing %v", ri.GetPairs())
				}
				writers[p.GetPlayerId()] = true
				partners[p.GetPartnerId()] = true
			}
			if len(writers) != n || len(partners) != n {
				t.Errorf("%d writers and %d written about, want %d", len(writers), len(partners), n)
			}
		})
	}
}

// TestTheAnonymousRoundHidesAuthorsUntilTheVoteCloses checks the brief's
// most important privacy rule.
func TestTheAnonymousRoundHidesAuthorsUntilTheVoteCloses(t *testing.T) {
	g, st, _ := start(t, 5, "")
	rec := &recorder{}
	for st.round < 2 || st.phase != phaseWrite {
		st = autoplay(t, g, st, phaseWrite, rec)
		if st.round < 2 {
			st, _ = expire(t, g, st)
		}
	}
	if !st.anonymous() {
		t.Fatalf("round 3 is not anonymous")
	}
	rec = &recorder{}
	st = autoplay(t, g, st, phaseResult, rec)
	var sawAnswers, sawResult bool
	for _, e := range rec.effects {
		send, ok := e.(game.Send) // every send, private ones included
		if !ok {
			continue
		}
		m := send.Msg.(*pb.EncoreServerMessage)
		if ap := m.GetAnswersPhase(); ap != nil {
			sawAnswers = true
			for _, a := range ap.GetAnswers() {
				if a.GetAuthorId() != "" {
					t.Errorf("answer %s names its author before the vote", a.GetId())
				}
			}
		}
		if cr := m.GetChallengeResult(); cr != nil {
			sawResult = true
			for _, r := range cr.GetResults() {
				if r.GetAuthorId() == "" {
					t.Errorf("the result leaves %s's author out", r.GetAnswerId())
				}
			}
		}
	}
	if !sawAnswers || !sawResult {
		t.Fatal("never saw the answers and the result")
	}
}

func TestChallengeVoting(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = expire(t, g, st) // → write
	refused(t, g, st, "p1", answerMsg(" \n "), codeAnswerEmpty)
	refused(t, g, st, "p1", answerMsg(strings.Repeat("a", season[0].maxLength+1)), codeAnswerTooLong)
	st, _ = act(t, g, st, "p1", answerMsg("first try"))
	// A target outside the accusation round is ignored, not refused.
	st, effects := act(t, g, st, "p1", accuseMsg("second try", "p2"))
	if ya := sent(effects, "p1")[0].GetYourAnswer(); ya.GetText() != "second try" || ya.GetTargetId() != "" {
		t.Errorf("YourAnswer = %v", ya)
	}
	st, _ = act(t, g, st, "p2", answerMsg("p2's answer"))
	// p3 and p4 never answer.

	st, effects = expire(t, g, st) // → answers
	ap := sent(effects, "")[0].GetAnswersPhase()
	if len(ap.GetAnswers()) != 4 || ap.GetAnswers()[2].GetText() != "" || ap.GetAnswers()[0].GetText() != "second try" {
		t.Fatalf("answers %v", ap.GetAnswers())
	}
	if got := sent(effects, "p1")[0].GetYourEntry().GetAnswerId(); got != "a1" {
		t.Errorf("p1's entry is %q", got)
	}
	st, _ = expire(t, g, st) // → vote
	refused(t, g, st, "p1", voteMsg("a1"), codeOwnAnswer)
	refused(t, g, st, "p1", voteMsg("a3"), codeNoSuchAnswer) // p3 wrote nothing
	refused(t, g, st, "p1", voteMsg("a9"), codeNoSuchAnswer)
	st, _ = act(t, g, st, "p1", voteMsg("a2"))
	refused(t, g, st, "p1", voteMsg("a2"), codeAlreadyDone)
	st, _ = act(t, g, st, "p2", voteMsg("a1"))
	st, _ = act(t, g, st, "p3", voteMsg("a1"))
	st, effects = act(t, g, st, "p4", voteMsg("a1"))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("all voted: clock = %v", tm)
	}

	st, effects = expire(t, g, st) // → result
	cr := sent(effects, "")[0].GetChallengeResult()
	if !slices.Equal(cr.GetWinnerIds(), []string{"p1"}) || cr.GetAdvantage() != pb.Advantage_ADVANTAGE_IMMUNITY ||
		!slices.Equal(cr.GetBonusIds(), []string{"p1"}) {
		t.Errorf("result %v", cr)
	}
	// p1 hears about the three votes, then the winner's bonus.
	news := scoreNewsFor(effects, "p1")
	if len(news) != 2 || news[0].GetDelta() != 3 || news[1].GetDelta() != int32(scoring.winnerBonus) ||
		news[1].GetReason() != pb.ScoreReason_SCORE_REASON_WINNER {
		t.Errorf("p1 was told %v", news)
	}
	if st.scores["p1"] != 5+3+2 || st.scores["p2"] != 6 || st.scores["p3"] != 5 {
		t.Errorf("scores %v", st.scores)
	}
	if ya := first(sent(effects, "p1"), func(m *pb.EncoreServerMessage) bool { return m.GetYourAdvantage() != nil }); ya == nil {
		t.Error("the winner was not told their advantage")
	}
}

// TestATiedChallengeIsDrawn: a tie for the top answer is settled by the
// show, so exactly one player holds the round's advantage. Both still keep
// the points their votes earned, and both get the winner's bonus.
func TestATiedChallengeIsDrawn(t *testing.T) {
	g, st := begin(t, 4)
	st, effects := playChallenge(t, g, st, allWrite(st), map[string]string{"p1": "p2", "p2": "p1", "p3": "p1", "p4": "p2"})
	cr := sent(effects, "")[0].GetChallengeResult()
	if !cr.GetDrawn() || len(cr.GetWinnerIds()) != 1 || len(st.holders) != 1 {
		t.Fatalf("winners %v (drawn %v), holders %v", cr.GetWinnerIds(), cr.GetDrawn(), st.holders)
	}
	if w := cr.GetWinnerIds()[0]; w != "p1" && w != "p2" {
		t.Errorf("drew %s, who was not tied", w)
	}
	if !slices.Equal(cr.GetBonusIds(), []string{"p1", "p2"}) {
		t.Errorf("bonus went to %v", cr.GetBonusIds())
	}
	if st.scores["p1"] != 5+2+2 || st.scores["p2"] != 5+2+2 {
		t.Errorf("scores %v", st.scores)
	}
	if a := first(sent(effects, cr.GetWinnerIds()[0]), func(m *pb.EncoreServerMessage) bool { return m.GetYourAdvantage() != nil }); a == nil {
		t.Error("the drawn winner was not told their advantage")
	}
}

func TestAClearWinnerIsNotDrawn(t *testing.T) {
	g, st := begin(t, 4)
	_, effects := playChallenge(t, g, st, allWrite(st), map[string]string{"p1": "p2", "p2": "p1", "p3": "p1", "p4": "p1"})
	if cr := sent(effects, "")[0].GetChallengeResult(); cr.GetDrawn() || !slices.Equal(cr.GetWinnerIds(), []string{"p1"}) {
		t.Errorf("result %v", cr)
	}
}

func TestTooFewAnswersSkipTheVote(t *testing.T) {
	t.Run("one answer wins by default", func(t *testing.T) {
		g, st := begin(t, 4)
		st, effects := playChallenge(t, g, st, map[string]string{"p2": "alone"}, nil)
		cr := sent(effects, "")[0].GetChallengeResult()
		if st.phase != phaseResult || !cr.GetVoteSkipped() || !slices.Equal(cr.GetWinnerIds(), []string{"p2"}) {
			t.Errorf("result %v", cr)
		}
		// Nobody judged it, so no votes and no winner's bonus: the spec's
		// "skip voting and award no vote points".
		if st.scores["p2"] != scoring.start || len(cr.GetBonusIds()) != 0 {
			t.Errorf("a vote nobody cast paid %d", st.scores["p2"]-scoring.start)
		}
	})
	t.Run("no answers, no winner", func(t *testing.T) {
		g, st := begin(t, 4)
		st, effects := playChallenge(t, g, st, nil, nil)
		cr := sent(effects, "")[0].GetChallengeResult()
		if !cr.GetVoteSkipped() || len(cr.GetWinnerIds()) != 0 || cr.GetAdvantage() != pb.Advantage_ADVANTAGE_UNSPECIFIED {
			t.Errorf("result %v", cr)
		}
		st, _ = toElimVote(t, g, st)
		if len(st.plays) != 0 || len(st.protected) != 0 {
			t.Errorf("advantages played with no winner: %v", st.plays)
		}
	})
	t.Run("no votes, no winner", func(t *testing.T) {
		g, st := begin(t, 4)
		st, effects := playChallenge(t, g, st, allWrite(st), nil)
		if cr := sent(effects, "")[0].GetChallengeResult(); cr.GetVoteSkipped() || len(cr.GetWinnerIds()) != 0 || len(cr.GetBonusIds()) != 0 {
			t.Errorf("result %v", cr)
		}
	})
}

// TestImmunity: the round one winner cannot be voted out; votes against them
// are taken and count for nothing.
func TestImmunity(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = playChallenge(t, g, st, allWrite(st), map[string]string{"p2": "p1", "p3": "p1", "p4": "p1", "p1": "p2"})
	st, effects := toElimVote(t, g, st)
	ev := sent(effects, "")[0].GetEliminationVotePhase()
	if !slices.Equal(ev.GetProtectedIds(), []string{"p1"}) || len(ev.GetPlays()) != 1 || ev.GetPlays()[0].GetTargetId() != "p1" {
		t.Fatalf("vote opened with %v", ev)
	}
	refused(t, g, st, "p1", elimMsg("p1"), codeOwnVote)
	refused(t, g, st, "p1", elimMsg("nobody"), codeNoSuchCandidate)
	st, effects = elimVotes(t, g, st, map[string]string{"p2": "p1", "p3": "p1", "p4": "p1", "p1": "p2"})
	er := sent(effects, "")[0].GetEliminationResult()
	if er.GetEliminatedId() != "p2" || er.GetDrawn() {
		t.Fatalf("eliminated %v", er)
	}
	// The tallies show the votes as cast, protected ones included.
	if er.GetTallies()[0].GetPlayerId() != "p1" || er.GetTallies()[0].GetVotes() != 3 {
		t.Errorf("tallies %v", er.GetTallies())
	}
	// p1 won (three votes and the bonus) and voted for the contestant who
	// went: a point. p2 lost two.
	if st.scores["p1"] != 5+3+2+1 || st.scores["p2"] != 5+1-2 {
		t.Errorf("scores %v", st.scores)
	}
}

func TestATiedEliminationGoesToARunoff(t *testing.T) {
	// Nobody votes in the challenge, so nobody is protected.
	setup := func(t *testing.T) (*Game, *state) {
		g, st := begin(t, 4)
		st, _ = playChallenge(t, g, st, allWrite(st), nil)
		st, _ = toElimVote(t, g, st)
		tie := map[string]string{"p1": "p2", "p2": "p1", "p3": "p1", "p4": "p2"}
		st, effects := elimVotes(t, g, st, tie)
		ev := sent(effects, "")[0].GetEliminationVotePhase()
		if st.phase != phaseElimVote || !ev.GetRunoff() || !slices.Equal(ev.GetCandidateIds(), []string{"p1", "p2"}) {
			t.Fatalf("after a tie: %s, %v", st.phase, ev)
		}
		refused(t, g, st, "p3", elimMsg("p4"), codeNoSuchCandidate)
		return g, st
	}

	t.Run("the runoff decides", func(t *testing.T) {
		g, st := setup(t)
		st, effects := elimVotes(t, g, st, map[string]string{"p3": "p1", "p4": "p1", "p2": "p1", "p1": "p2"})
		er := sent(effects, "")[0].GetEliminationResult()
		if er.GetEliminatedId() != "p1" || er.GetDrawn() || len(er.GetRunoffTallies()) == 0 {
			t.Fatalf("result %v", er)
		}
		// p2 and p3 named p1 in the first vote, p4 only in the runoff: each
		// earns the point once.
		for _, id := range []string{"p2", "p3", "p4"} {
			if st.scores[id] != scoring.start+scoring.correctVote {
				t.Errorf("%s has %d", id, st.scores[id])
			}
		}
	})
	t.Run("a tied runoff is drawn", func(t *testing.T) {
		g, st := setup(t)
		st, effects := elimVotes(t, g, st, map[string]string{"p1": "p2", "p2": "p1", "p3": "p1", "p4": "p2"})
		er := sent(effects, "")[0].GetEliminationResult()
		if !er.GetDrawn() || (er.GetEliminatedId() != "p1" && er.GetEliminatedId() != "p2") || st.phase != phaseElimResult {
			t.Fatalf("result %v", er)
		}
	})
}

func TestAnEliminationNobodyVotesInIsDrawn(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = playChallenge(t, g, st, nil, nil)
	st, _ = toElimVote(t, g, st)
	st, effects := expire(t, g, st)
	er := sent(effects, "")[0].GetEliminationResult()
	if st.phase != phaseElimResult || !er.GetDrawn() || er.GetEliminatedId() == "" {
		t.Fatalf("result %v", er)
	}
}

// TestAThreeWayTieStillProtectsOnlyOne: three players each vote for a
// different answer. Under the old shared-advantage rule all three would have
// been immune, which protects nobody; now one is drawn and the vote means
// something.
func TestAThreeWayTieStillProtectsOnlyOne(t *testing.T) {
	g, st := begin(t, 4)
	st, effects := playChallenge(t, g, st, allWrite(st), map[string]string{"p1": "p2", "p2": "p3", "p3": "p1"})
	if cr := sent(effects, "")[0].GetChallengeResult(); len(cr.GetBonusIds()) != 3 {
		t.Errorf("the bonus went to %v, want all three tied", cr.GetBonusIds())
	}
	st, effects = toElimVote(t, g, st)
	ev := sent(effects, "")[0].GetEliminationVotePhase()
	if len(ev.GetPlays()) != 1 || len(ev.GetProtectedIds()) != 1 {
		t.Fatalf("vote opened with %v", ev)
	}
}

// withAdvantage plays round one of a 4-player season with a as its
// advantage, p1 winning it, up to the advantage phase.
func withAdvantage(t *testing.T, a pb.Advantage) (*Game, *state) {
	t.Helper()
	g, st := begin(t, 4)
	// The schedule is the test's own copy: nothing else shares it.
	st.advantages = slices.Clone(st.advantages)
	st.advantages[0] = a
	st, effects := playChallenge(t, g, st, allWrite(st), map[string]string{"p2": "p1", "p3": "p1", "p4": "p1", "p1": "p2"})
	if ya := first(sent(effects, "p1"), func(m *pb.EncoreServerMessage) bool { return m.GetYourAdvantage() != nil }); ya.GetYourAdvantage().GetAdvantage() != a {
		t.Fatalf("p1 was told %v", ya)
	}
	st, effects = expire(t, g, st)
	if ap := sent(effects, "")[0].GetAdvantagePhase(); st.phase != phaseAdvantage || !slices.Equal(ap.GetHolderIds(), []string{"p1"}) {
		t.Fatalf("advantage phase: %s %v", st.phase, ap)
	}
	refused(t, g, st, "p2", useMsg("p3"), codeNoAdvantage)
	return g, st
}

func TestAimedAdvantages(t *testing.T) {
	// After round one p1 has 10 (three votes and the winner's bonus), p2 6,
	// p3 and p4 5.
	tests := []struct {
		name      string
		adv       pb.Advantage
		target    string
		badTarget string
		votes     map[string]string // the elimination
		wantOut   string
		wantScore map[string]int // before the elimination's points
		check     func(t *testing.T, ev *pb.EliminationVotePhase)
	}{
		{
			name: "bodyguard protects someone else", adv: pb.Advantage_ADVANTAGE_BODYGUARD,
			target: "p2", badTarget: "p1",
			votes:   map[string]string{"p1": "p2", "p3": "p2", "p4": "p3", "p2": "p3"},
			wantOut: "p3",
			check: func(t *testing.T, ev *pb.EliminationVotePhase) {
				if !slices.Equal(ev.GetProtectedIds(), []string{"p2"}) {
					t.Errorf("protected %v", ev.GetProtectedIds())
				}
			},
		},
		{
			name: "point swap trades scores", adv: pb.Advantage_ADVANTAGE_POINT_SWAP,
			target: "p3", badTarget: "p1",
			votes:     map[string]string{"p1": "p4", "p2": "p4", "p3": "p4", "p4": "p1"},
			wantOut:   "p4",
			wantScore: map[string]int{"p1": 5, "p3": 10},
		},
		{
			name: "bonus points, on yourself", adv: pb.Advantage_ADVANTAGE_BONUS,
			target: "p1", badTarget: "nobody",
			votes:     map[string]string{"p1": "p4", "p2": "p4", "p3": "p4", "p4": "p1"},
			wantOut:   "p4",
			wantScore: map[string]int{"p1": 12},
		},
		{
			// Two votes each for p3 and p4, but p4 starts with one more.
			name: "nomination tips a tie", adv: pb.Advantage_ADVANTAGE_NOMINATION,
			target: "p4", badTarget: "p1",
			votes:   map[string]string{"p1": "p4", "p2": "p3", "p3": "p4", "p4": "p3"},
			wantOut: "p4",
		},
		{
			name: "vote block", adv: pb.Advantage_ADVANTAGE_VOTE_BLOCK,
			target: "p2", badTarget: "p1",
			votes:   map[string]string{"p1": "p3", "p3": "p4", "p4": "p3"},
			wantOut: "p3",
			check: func(t *testing.T, ev *pb.EliminationVotePhase) {
				if !slices.Equal(ev.GetBlockedIds(), []string{"p2"}) {
					t.Errorf("blocked %v", ev.GetBlockedIds())
				}
			},
		},
		{
			// Two against p2, one thrown out; two against p3 stand.
			name: "vote cancel", adv: pb.Advantage_ADVANTAGE_VOTE_CANCEL,
			target: "p2", badTarget: "nobody",
			votes:   map[string]string{"p1": "p2", "p3": "p2", "p4": "p3", "p2": "p3"},
			wantOut: "p3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, st := withAdvantage(t, tt.adv)
			refused(t, g, st, "p1", useMsg(tt.badTarget), codeBadTarget)
			st, effects := act(t, g, st, "p1", useMsg(tt.target))
			if got := sent(effects, "p1")[0].GetYourAdvantage().GetTargetId(); got != tt.target {
				t.Errorf("YourAdvantage target %q", got)
			}
			refused(t, g, st, "p1", useMsg(tt.target), codeAlreadyDone)

			st, effects = expire(t, g, st) // → elimination vote
			ev := sent(effects, "")[0].GetEliminationVotePhase()
			if len(ev.GetPlays()) != 1 || ev.GetPlays()[0].GetTargetId() != tt.target || ev.GetPlays()[0].GetAdvantage() != tt.adv {
				t.Errorf("plays %v", ev.GetPlays())
			}
			for id, want := range tt.wantScore {
				if st.scores[id] != want {
					t.Errorf("%s has %d, want %d", id, st.scores[id], want)
				}
				// Told privately, and only them.
				if first(sent(effects, id), func(m *pb.EncoreServerMessage) bool { return m.GetYourScore() != nil }) == nil {
					t.Errorf("%s was not told their new score", id)
				}
			}
			if tt.check != nil {
				tt.check(t, ev)
			}
			if tt.adv == pb.Advantage_ADVANTAGE_VOTE_BLOCK {
				refused(t, g, st, "p2", elimMsg("p3"), codeCannotVote)
			}
			st, effects = elimVotes(t, g, st, tt.votes)
			if got := sent(effects, "")[0].GetEliminationResult().GetEliminatedId(); got != tt.wantOut {
				t.Errorf("eliminated %q, want %q", got, tt.wantOut)
			}
		})
	}
}

func TestAnUnusedAdvantageIsLost(t *testing.T) {
	g, st := withAdvantage(t, pb.Advantage_ADVANTAGE_BODYGUARD)
	st, effects := expire(t, g, st)
	if ev := sent(effects, "")[0].GetEliminationVotePhase(); st.phase != phaseElimVote || len(ev.GetPlays()) != 0 || len(ev.GetProtectedIds()) != 0 {
		t.Errorf("an unused bodyguard did something: %v", ev)
	}
}

// TestTheRecast follows one elimination through the goodbye to the new
// identity: same player, new everything else.
func TestTheRecast(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = playChallenge(t, g, st, nil, nil)
	st, _ = toElimVote(t, g, st)
	st, _ = elimVotes(t, g, st, map[string]string{"p1": "p3", "p2": "p3", "p3": "p1", "p4": "p3"})
	if st.eliminated != "p3" || st.scores["p3"] != scoring.start-scoring.recastPenalty {
		t.Fatalf("eliminated %q with %d", st.eliminated, st.scores["p3"])
	}
	before := st.cast["p3"]

	st, effects := expire(t, g, st) // → goodbye
	if gp := sent(effects, "")[0].GetGoodbyePhase(); st.phase != phaseGoodbye || gp.GetPlayerId() != "p3" {
		t.Fatalf("goodbye: %s %v", st.phase, gp)
	}
	refused(t, g, st, "p1", goodbyeMsg("not me"), codeNotEliminated)
	refused(t, g, st, "p3", goodbyeMsg(""), codeGoodbyeEmpty)
	refused(t, g, st, "p3", goodbyeMsg(strings.Repeat("b", maxGoodbyeLength+1)), codeGoodbyeTooLong)
	st, effects = act(t, g, st, "p3", goodbyeMsg("Tell my plants I love them"))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("goodbye sent: clock %v", tm)
	}
	refused(t, g, st, "p3", goodbyeMsg("again"), codeAlreadyDone)

	st, effects = expire(t, g, st) // → re-entry
	re := sent(effects, "")[0].GetReentry()
	if st.phase != phaseReentry || re.GetGoodbye() != "Tell my plants I love them" || re.GetPlayerId() != "p3" {
		t.Fatalf("re-entry %v", re)
	}
	after := st.cast["p3"]
	if after.version != 2 || after.name == before.name || after.tag == before.tag || after.lookID == before.lookID {
		t.Errorf("recast from %+v to %+v", before, after)
	}
	// "Ana" with one vowel changed: same length, one letter different, and
	// that letter a vowel in both names.
	if !oneVowelOff(before.name, after.name) {
		t.Errorf("%q became %q, not one vowel off", before.name, after.name)
	}
	if re.GetAfter().GetName() != after.name || !slices.Equal(re.GetAfter().GetPreviousNames(), []string{"Ana"}) ||
		re.GetBefore().GetName() != "Ana" {
		t.Errorf("re-entry says %v → %v", re.GetBefore(), re.GetAfter())
	}
	if !st.isPresent("p3") {
		t.Error("the recast player left the season")
	}

	// And straight on into round two, with the same four players.
	st, _ = expire(t, g, st)
	if st.phase != phaseIntro || st.round != 1 || len(st.players) != 4 {
		t.Errorf("after the re-entry: %s round %d, %d players", st.phase, st.round+1, len(st.players))
	}
}

// oneVowelOff reports whether b is a with exactly one vowel swapped for
// another, case kept.
func oneVowelOff(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return false
	}
	diffs := 0
	for i := range ra {
		if ra[i] == rb[i] {
			continue
		}
		diffs++
		la, lb := unicode.ToLower(ra[i]), unicode.ToLower(rb[i])
		if !strings.ContainsRune(vowels, la) || !strings.ContainsRune(vowels, lb) ||
			unicode.IsUpper(ra[i]) != unicode.IsUpper(rb[i]) {
			return false
		}
	}
	return diffs == 1
}

func TestScoresNeverGoBelowZero(t *testing.T) {
	g, st := begin(t, 4)
	st.scores = map[string]int{"p1": 1, "p2": 5, "p3": 5, "p4": 5}
	st, _ = playChallenge(t, g, st, nil, nil)
	st, _ = toElimVote(t, g, st)
	st, effects := elimVotes(t, g, st, map[string]string{"p2": "p1", "p3": "p1", "p4": "p1", "p1": "p2"})
	ys := first(sent(effects, "p1"), func(m *pb.EncoreServerMessage) bool { return m.GetYourScore() != nil }).GetYourScore()
	if st.scores["p1"] != 0 || ys.GetScore() != 0 || ys.GetDelta() != -1 {
		t.Errorf("p1 has %d, told %v", st.scores["p1"], ys)
	}
}

func TestAStaleClockIsIgnored(t *testing.T) {
	g, st := begin(t, 4)
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: "r0:casting:false"}})
	if err != nil || next != game.State(st) {
		t.Fatalf("a stale clock moved the season: %v", err)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale clock cancelled the live one")
	}
}

func TestHostControls(t *testing.T) {
	g, st := begin(t, 4)
	refused(t, g, st, "p1", nextMsg, codeNotHost)
	refused(t, g, st, "p1", finishMsg, codeNotHost)
	_, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, finishMsg)})
	if rejectCode(err) != codeNotOver {
		t.Errorf("Finish mid-season: %v", err)
	}

	st, _ = host(t, g, st, nextMsg)
	if st.phase != phaseWrite {
		t.Fatalf("Next went to %s", st.phase)
	}
	st, effects := host(t, g, st, endMsg)
	fr := sent(effects, "")[0].GetFinalResult()
	if st.phase != phaseFinal || !fr.GetEndedEarly() || len(fr.GetStandings()) != 4 || len(fr.GetFinaleVotes()) != 0 {
		t.Fatalf("End: %s %v", st.phase, fr)
	}
	if _, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, nextMsg)}); rejectCode(err) != codeMatchOver {
		t.Errorf("Next after the end: %v", err)
	}
	_, effects = host(t, g, st, finishMsg)
	if len(effects) != 1 {
		t.Fatalf("Finish: %v", effects)
	}
	if end, ok := effects[0].(game.EndGame); !ok || end.Reason != "finished" {
		t.Errorf("Finish: %v", effects)
	}
}

// TestAdvanceLeavesTheOldStateAlone: Advance must return a new state, never
// change the one it was handed.
func TestAdvanceLeavesTheOldStateAlone(t *testing.T) {
	g, st := begin(t, 4)
	st, _ = expire(t, g, st)
	snapshot := fmt.Sprintf("%+v", *st)
	act(t, g, st, "p1", answerMsg("hello"))
	expire(t, g, st)
	if got := fmt.Sprintf("%+v", *st); got != snapshot {
		t.Error("Advance changed the state it was given")
	}
}

func TestBadPayloadsAreErrorsNotRejections(t *testing.T) {
	g, st := begin(t, 4)
	_, _, err := g.Advance(st, game.Event{PlayerID: "p1", Data: []byte("{not json")})
	if err == nil || rejectCode(err) != "<other>" {
		t.Errorf("garbage: %v", err)
	}
	_, _, err = g.Advance(st, game.Event{PlayerID: "p1", Data: []byte("{}")})
	if err == nil || rejectCode(err) != "<other>" {
		t.Errorf("empty message: %v", err)
	}
}
