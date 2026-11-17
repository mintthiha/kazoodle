package friendprint

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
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

// TestTheThemeVote opens a match and checks the vote: three themes, one vote
// each, the most-voted theme wins and deals one role per player.
func TestTheThemeVote(t *testing.T) {
	g, st := start(t, 4, "")
	if st.phase != phaseTheme || len(st.offers) != themesOffered {
		t.Fatalf("starts in %s with %d themes", st.phase, len(st.offers))
	}
	refused(t, g, st, "p1", lockMsg, codeTooLate)
	refused(t, g, st, "p1", themeMsg("no-such-theme"), codeNoSuchTheme)
	refused(t, g, st, "intruder", themeMsg(st.offers[0]), codeNotPlaying)

	want := st.offers[2]
	st, effects := act(t, g, st, "p1", themeMsg(want))
	if got := msgs(effects, "p1")[0].GetYourThemeVote().GetThemeId(); got != want {
		t.Errorf("YourThemeVote = %q", got)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a vote restarted the phase clock")
	}
	refused(t, g, st, "p1", themeMsg(st.offers[0]), codeAlreadyDone)

	st, _ = act(t, g, st, "p2", themeMsg(want))
	st, _ = act(t, g, st, "p3", themeMsg(st.offers[0]))
	st, effects = act(t, g, st, "p4", themeMsg(st.offers[1]))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("all in: clock = %v, want the settle pause", tm)
	}

	st, effects = expire(t, g, st)
	rp := msgs(effects, "")[0].GetRolesPhase()
	if st.phase != phaseRoles || rp.GetTheme().GetId() != want || rp.GetDrawn() {
		t.Fatalf("the vote led to %s with theme %q (drawn %v), want %q", st.phase, rp.GetTheme().GetId(), rp.GetDrawn(), want)
	}
	if !slices.Equal(rp.GetThemeVotes(), []int32{1, 1, 2}) {
		t.Errorf("theme votes = %v", rp.GetThemeVotes())
	}
	if len(rp.GetRoles()) != 4 {
		t.Errorf("%d roles for 4 players", len(rp.GetRoles()))
	}
	for _, r := range rp.GetRoles() {
		if r.GetName() == "" || r.GetDescription() == "" {
			t.Errorf("role %s has no words", r.GetId())
		}
	}
}

func TestATiedOrEmptyThemeVoteIsDrawn(t *testing.T) {
	g, st := start(t, 3, "")
	st, effects := expire(t, g, st) // nobody voted
	rp := msgs(effects, "")[0].GetRolesPhase()
	if !rp.GetDrawn() || !slices.Contains(st.offers, st.theme) {
		t.Errorf("an empty vote: drawn %v, theme %q of %v", rp.GetDrawn(), st.theme, st.offers)
	}
}

// TestAUnanimousRound plays a round where every ballot agrees, checking the
// ballot rules, what is kept private, and the scoring.
func TestAUnanimousRound(t *testing.T) {
	g, st := start(t, 4, "")
	st, _ = expire(t, g, st)
	st, effects := expire(t, g, st)
	if st.phase != phaseAssign {
		t.Fatalf("got to %s", st.phase)
	}
	// 30s plus 10s for each of the 4 roles, and the 2s grace.
	if tm, _ := clock(effects); tm == nil || tm.After != 72*time.Second {
		t.Errorf("matching clock = %v, want 72s", tm)
	}
	if got := msgs(effects, "")[0].GetAssignPhase().GetSeconds(); got != 70 {
		t.Errorf("players are shown %ds, want 70", got)
	}

	// ── saving: partial is fine, broken is not, and only the saver hears ──
	full := rotated(st, 0)
	half := map[string]string{st.roles[0]: "p1"}
	refused(t, g, st, "p1", lockMsg, codeIncomplete)
	st, effects = act(t, g, st, "p1", saveMsg(half))
	if len(msgs(effects, "")) != 0 {
		t.Error("a save was broadcast")
	}
	yb := msgs(effects, "p1")[0].GetYourBallot()
	if yb.GetLocked() || len(yb.GetAssignments()) != 1 {
		t.Errorf("YourBallot after a half save = %v", yb)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a save restarted the phase clock")
	}
	refused(t, g, st, "p1", lockMsg, codeIncomplete)
	refused(t, g, st, "p1", saveMsg(map[string]string{st.roles[0]: "p1", st.roles[1]: "p1"}), codeDuplicatePlayer)
	refused(t, g, st, "p1", saveMsg(map[string]string{"made-up": "p1"}), codeUnknownRole)
	refused(t, g, st, "p1", saveMsg(map[string]string{st.roles[0]: "stranger"}), codeUnknownPlayer)

	// A save replaces the ballot, and a blank entry clears a role.
	st, _ = act(t, g, st, "p1", saveMsg(map[string]string{st.roles[0]: "", st.roles[1]: "p3"}))
	if b := st.ballots["p1"]; len(b) != 1 || b[st.roles[1]] != "p3" {
		t.Errorf("after the second save the ballot is %v", b)
	}

	// ── locking ──
	st, _ = act(t, g, st, "p1", saveMsg(full))
	st, effects = act(t, g, st, "p1", lockMsg)
	if !msgs(effects, "p1")[0].GetYourBallot().GetLocked() {
		t.Error("YourBallot does not say locked")
	}
	pg := msgs(effects, "")[0].GetProgress().GetPlayers()
	if len(pg) != 4 || !pg[0].GetDone() || pg[1].GetDone() {
		t.Errorf("progress after one lock = %v", pg)
	}
	refused(t, g, st, "p1", saveMsg(half), codeBallotLocked)
	refused(t, g, st, "p1", lockMsg, codeAlreadyDone)

	// ── nothing sent to the room so far gives a ballot away ──
	st, effects = ballotAll(t, g, st, unanimous)
	if st.phase != phaseReveal {
		t.Fatalf("ballots led to %s", st.phase)
	}

	// ── the reveals: one per role, each with a clear winner ──
	for i := range st.roles {
		rr := msgs(effects, "")[0].GetRoleReveal()
		if rr.GetIndex() != int32(i+1) || rr.GetTotal() != 4 || rr.GetRoleId() != st.roles[i] {
			t.Fatalf("reveal %d = %v", i, rr)
		}
		if rr.GetWinnerId() != st.cast[i] || len(rr.GetTiedIds()) != 0 {
			t.Errorf("role %d went to %q (tied %v), want %s", i, rr.GetWinnerId(), rr.GetTiedIds(), st.cast[i])
		}
		if len(rr.GetTallies()) != 1 || rr.GetTallies()[0].GetVotes() != 4 || len(rr.GetScorerIds()) != 4 {
			t.Errorf("role %d: tallies %v, scorers %v", i, rr.GetTallies(), rr.GetScorerIds())
		}
		refused(t, g, st, "p2", saveMsg(full), codeTooLate)
		st, effects = expire(t, g, st)
	}

	// ── recap, then the leaderboard ──
	if st.phase != phaseRecap {
		t.Fatalf("the last reveal led to %s", st.phase)
	}
	rc := msgs(effects, "")[0].GetRoundRecap()
	for i, r := range rc.GetResults() {
		if r.GetWinnerId() != st.cast[i] || r.GetVotes() != 4 || r.GetTieBreak() {
			t.Errorf("recap %d = %v", i, r)
		}
	}
	st, effects = expire(t, g, st)
	lb := msgs(effects, "")[0].GetLeaderboard()
	for _, s := range lb.GetStandings() {
		// Four roles, each matched by all four players: a point per role.
		if s.GetScore() != 4 || s.GetDelta() != 4 || s.GetRank() != 1 {
			t.Errorf("standing = %v, want 4 points and rank 1", s)
		}
	}

	// ── and the next round starts clean, on a theme not played yet ──
	played := st.theme
	st, effects = expire(t, g, st)
	tv := msgs(effects, "")[0].GetThemeVotePhase()
	if st.phase != phaseTheme || tv.GetRound() != 2 || len(st.ballots) != 0 {
		t.Fatalf("round 2 opens in %s: %v", st.phase, tv)
	}
	if slices.Contains(st.offers, played) {
		t.Errorf("round 2 offers %v, which includes the theme just played", st.offers)
	}
}

// TestNoBroadcastCarriesABallot plays a whole match and checks that the room
// is never sent a YourBallot, and that a private one only goes to its owner.
func TestNoBroadcastCarriesABallot(t *testing.T) {
	g, st := start(t, 5, "")
	check := func(effects []game.Effect) {
		t.Helper()
		for _, e := range effects {
			s, ok := e.(game.Send)
			if !ok {
				continue
			}
			m := s.Msg.(*pb.FriendprintServerMessage)
			private := m.GetYourBallot() != nil || m.GetYourThemeVote() != nil || m.GetYourDefence() != nil || m.GetYourTieVote() != nil
			if private && len(s.To) != 1 {
				t.Fatalf("a private message went to %v: %v", s.To, m)
			}
		}
	}
	for st.phase != phaseFinal {
		var effects []game.Effect
		if st.phase == phaseAssign {
			for i, p := range st.cast {
				st, effects = act(t, g, st, p, saveMsg(rotated(st, i%2)))
				check(effects)
				st, effects = act(t, g, st, p, lockMsg)
				check(effects)
			}
		}
		st, effects = expire(t, g, st)
		check(effects)
	}
}

// tiedRound takes a four-player match to its first reveal with every role
// tied two-two: two ballots say seat i, two say the seat after.
func tiedRound(t *testing.T) (*Game, *state, []game.Effect) {
	t.Helper()
	g, st := start(t, 4, "")
	st = toAssign(t, g, st)
	st, effects := ballotAll(t, g, st, func(seat int) int { return seat / 2 })
	return g, st, effects
}

// TestATieBreakWonByVote follows one tied role through its defence, vote and
// verdict.
func TestATieBreakWonByVote(t *testing.T) {
	g, st, effects := tiedRound(t)

	rr := msgs(effects, "")[0].GetRoleReveal()
	if rr.GetWinnerId() != "" || !slices.Equal(rr.GetTiedIds(), []string{"p1", "p2"}) || len(rr.GetScorerIds()) != 0 {
		t.Fatalf("the tied reveal = %v", rr)
	}
	if len(st.points) != 0 {
		t.Errorf("points were paid before the tie-break: %v", st.points)
	}

	// ── defence: only the tied players, one word each ──
	st, effects = expire(t, g, st)
	dp := msgs(effects, "")[0].GetDefencePhase()
	if st.phase != phaseDefence || !slices.Equal(dp.GetCandidateIds(), []string{"p1", "p2"}) || dp.GetSuddenDeath() {
		t.Fatalf("defence = %v (phase %s)", dp, st.phase)
	}
	refused(t, g, st, "p3", defenceMsg("me"), codeNotCandidate)
	refused(t, g, st, "p1", defenceMsg("two words"), codeOneWord)
	refused(t, g, st, "p1", defenceMsg("  "), codeWordEmpty)
	refused(t, g, st, "p1", defenceMsg(strings.Repeat("x", maxDefenceLength+1)), codeWordTooLong)
	st, effects = act(t, g, st, "p1", defenceMsg(" spreadsheets "))
	if got := msgs(effects, "p1")[0].GetYourDefence().GetWord(); got != "spreadsheets" {
		t.Errorf("YourDefence = %q", got)
	}
	refused(t, g, st, "p1", defenceMsg("again"), codeAlreadyDone)

	// p2 never writes anything; the clock closes the defence.
	st, effects = expire(t, g, st)
	tv := msgs(effects, "")[0].GetTieVotePhase()
	if st.phase != phaseTieVote || !slices.Equal(tv.GetVoterIds(), []string{"p3", "p4"}) {
		t.Fatalf("tie vote = %v (phase %s)", tv, st.phase)
	}
	if d := tv.GetDefences(); len(d) != 2 || d[0].GetWord() != "spreadsheets" || d[1].GetWord() != "" {
		t.Errorf("defences = %v", d)
	}

	// ── the vote: the others, for a tied player ──
	refused(t, g, st, "p1", tieVoteMsg("p1"), codeCannotVote)
	refused(t, g, st, "p3", tieVoteMsg("p4"), codeNoSuchCandidate)
	st, _ = act(t, g, st, "p3", tieVoteMsg("p2"))
	refused(t, g, st, "p3", tieVoteMsg("p1"), codeAlreadyDone)
	st, effects = act(t, g, st, "p4", tieVoteMsg("p2"))
	if tm, _ := clock(effects); tm == nil || tm.After != defaultTimings.settle {
		t.Errorf("all voted: clock = %v, want the settle pause", tm)
	}

	// ── the verdict: p2 takes the role, the bonus, and their voters score ──
	st, effects = expire(t, g, st)
	tr := msgs(effects, "")[0].GetTieResult()
	if st.phase != phaseVerdict || tr.GetWinnerId() != "p2" || tr.GetOutcome() != pb.TieOutcome_TIE_OUTCOME_VOTE || tr.GetBonus() != tieBreakBonus {
		t.Fatalf("verdict = %v (phase %s)", tr, st.phase)
	}
	// Seats 2 and 3 (p3, p4) gave role 0 to the seat after seat 0: p2.
	if !slices.Equal(tr.GetScorerIds(), []string{"p3", "p4"}) {
		t.Errorf("scorers = %v, want p3 and p4", tr.GetScorerIds())
	}
	want := map[string]int{"p2": tieBreakBonus, "p3": pointsPerMatch, "p4": pointsPerMatch}
	for id, pts := range want {
		if st.points[id] != pts {
			t.Errorf("%s has %d points, want %d", id, st.points[id], pts)
		}
	}
	if st.points["p1"] != 0 {
		t.Errorf("p1 lost the tie-break and has %d points", st.points["p1"])
	}

	// The verdict's clock moves on to the next role's reveal.
	st, effects = expire(t, g, st)
	if st.phase != phaseReveal || msgs(effects, "")[0].GetRoleReveal().GetIndex() != 2 {
		t.Errorf("after the verdict: %s", st.tag())
	}
}

// TestATiedTieBreakGoesToSuddenDeathThenChance checks a round can never
// stall: a tied vote reruns once, and a second tie is drawn, with no bonus.
func TestATiedTieBreakGoesToSuddenDeathThenChance(t *testing.T) {
	// play runs the same tie-break from scratch and returns how it ended.
	play := func() (*state, *pb.TieResult) {
		g, st, _ := tiedRound(t)
		st, _ = expire(t, g, st) // → defence
		st, _ = expire(t, g, st) // → vote
		st, _ = act(t, g, st, "p3", tieVoteMsg("p1"))
		st, _ = act(t, g, st, "p4", tieVoteMsg("p2"))

		st, effects := expire(t, g, st)
		dp := msgs(effects, "")[0].GetDefencePhase()
		if st.phase != phaseDefence || !dp.GetSuddenDeath() || !slices.Equal(dp.GetCandidateIds(), []string{"p1", "p2"}) {
			t.Fatalf("a tied vote led to %s: %v", st.phase, dp)
		}
		// The rerun is a fresh defence: the first lap's words are gone.
		if len(st.tie.words) != 0 {
			t.Errorf("sudden death kept the old words: %v", st.tie.words)
		}
		st, _ = act(t, g, st, "p1", defenceMsg("again"))
		st, _ = expire(t, g, st) // → vote; nobody votes this time
		st, effects = expire(t, g, st)
		return st, msgs(effects, "")[0].GetTieResult()
	}

	st, tr := play()
	if st.phase != phaseVerdict || tr.GetOutcome() != pb.TieOutcome_TIE_OUTCOME_CHANCE || tr.GetBonus() != 0 {
		t.Fatalf("a second tie led to %s: %v", st.phase, tr)
	}
	winner := tr.GetWinnerId()
	if winner != "p1" && winner != "p2" {
		t.Errorf("chance picked %q, who was not tied", winner)
	}
	// p1 and p2 each put themselves on this role, so the winner scores the
	// one point for matching the room, and nothing for the coin toss.
	if st.points[winner] != pointsPerMatch {
		t.Errorf("a role won by chance paid %d, want %d", st.points[winner], pointsPerMatch)
	}
	// The draw comes from the match's seed, not from a live generator, so
	// the same match always draws the same way.
	if _, again := play(); again.GetWinnerId() != winner {
		t.Error("the same match drew a different winner the second time")
	}
}

// TestWhenTheWholeRoomIsTied uses three players who each say something
// different, so every role is a three-way tie between everyone there is.
func TestWhenTheWholeRoomIsTied(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAssign(t, g, st)
	st, _ = ballotAll(t, g, st, func(seat int) int { return seat })
	st, _ = expire(t, g, st) // → defence
	st, effects := expire(t, g, st)
	tv := msgs(effects, "")[0].GetTieVotePhase()
	if !slices.Equal(tv.GetVoterIds(), []string{"p1", "p2", "p3"}) {
		t.Fatalf("voters = %v, want everyone", tv.GetVoterIds())
	}
	refused(t, g, st, "p1", tieVoteMsg("p1"), codeOwnVote)
	st, _ = act(t, g, st, "p1", tieVoteMsg("p2"))
	st, _ = act(t, g, st, "p2", tieVoteMsg("p3"))
	st, _ = act(t, g, st, "p3", tieVoteMsg("p2"))
	st, effects = expire(t, g, st)
	if tr := msgs(effects, "")[0].GetTieResult(); tr.GetWinnerId() != "p2" || tr.GetTallies()[0].GetVotes() != 2 {
		t.Errorf("verdict = %v", tr)
	}
}

// TestTheClockCountsBallotsAsTheyStand: nobody locks. What each player had
// saved is their ballot, and a role nobody matched goes to nobody.
func TestTheClockCountsBallotsAsTheyStand(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAssign(t, g, st)
	first := st.roles[0]
	st, _ = act(t, g, st, "p1", saveMsg(map[string]string{first: "p3"}))
	st, _ = act(t, g, st, "p2", saveMsg(map[string]string{first: "p3"}))

	st, effects := expire(t, g, st)
	rr := msgs(effects, "")[0].GetRoleReveal()
	if rr.GetWinnerId() != "p3" || !slices.Equal(rr.GetScorerIds(), []string{"p1", "p2"}) {
		t.Fatalf("the saved halves were not counted: %v", rr)
	}
	st, effects = expire(t, g, st)
	rr = msgs(effects, "")[0].GetRoleReveal()
	if st.phase != phaseReveal || rr.GetWinnerId() != "" || len(rr.GetTiedIds()) != 0 || len(rr.GetTallies()) != 0 {
		t.Fatalf("a role nobody matched: %v", rr)
	}
	// No tie-break for it: the next clock goes to the next role.
	st, _ = expire(t, g, st)
	if st.phase != phaseReveal || st.cursor != 2 {
		t.Errorf("after an unmatched role: %s", st.tag())
	}
}

func TestAStaleClockIsIgnored(t *testing.T) {
	g, st := start(t, 3, "")
	old := st.tag()
	st, _ = expire(t, g, st)
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: old}})
	if err != nil || next != game.State(st) {
		t.Fatalf("a stale clock changed the state (err %v)", err)
	}
	if _, kept := clock(effects); !kept {
		t.Error("a stale clock cancelled the running one")
	}
}

func TestHostControls(t *testing.T) {
	g, st := start(t, 3, "")
	for _, msg := range []*pb.FriendprintClientMessage{nextMsg, endMsg, finishMsg} {
		refused(t, g, st, "p1", msg, codeNotHost)
	}
	// Finish is only for the final screen.
	if _, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, finishMsg)}); rejectCode(err) != codeNotOver {
		t.Errorf("Finish mid-match: %v", err)
	}

	st, _ = host(t, g, st, nextMsg)
	if st.phase != phaseRoles {
		t.Fatalf("Next led to %s", st.phase)
	}

	st, effects := host(t, g, st, endMsg)
	fr := msgs(effects, "")[0].GetFinalResult()
	if st.phase != phaseFinal || !fr.GetEndedEarly() {
		t.Fatalf("End led to %s: %v", st.phase, fr)
	}
	if tm, kept := clock(effects); tm != nil || kept {
		t.Error("the final screen has a clock")
	}
	for _, msg := range []*pb.FriendprintClientMessage{nextMsg, endMsg} {
		if _, _, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, msg)}); rejectCode(err) != codeMatchOver {
			t.Errorf("after the end: %v", err)
		}
	}
	_, effects = host(t, g, st, finishMsg)
	if end, ok := effects[0].(game.EndGame); !ok || end.Reason != "finished" {
		t.Errorf("Finish = %v", effects)
	}
}

// TestAWholeMatch plays three rounds with a mix of agreement and ties and
// checks what the brief's acceptance list asks of the end: scores carried
// across rounds, no theme twice, titles built only from roles really earned,
// and a winner.
func TestAWholeMatch(t *testing.T) {
	g, st := start(t, 4, "")
	themes := map[string]bool{}
	earnedBy := map[string][]string{} // player -> role names, from the recaps
	total := map[string]int32{}

	for round := 0; round < defaultRounds; round++ {
		st = toAssign(t, g, st)
		if themes[st.theme] {
			t.Errorf("round %d replays theme %s", round+1, st.theme)
		}
		themes[st.theme] = true
		th, _ := themeByID(st.theme)

		// Round 1 is unanimous; later rounds split two-two, so every role
		// goes to a tie-break that the clocks then settle by chance.
		k := unanimous
		if round > 0 {
			k = func(seat int) int { return seat / 2 }
		}
		var effects []game.Effect
		st, effects = ballotAll(t, g, st, k)
		for st.phase != phaseStandings {
			if rc := msgs(effects, ""); len(rc) > 0 && rc[0].GetRoundRecap() != nil {
				for _, r := range rc[0].GetRoundRecap().GetResults() {
					role, _ := th.roleByID(r.GetRoleId())
					earnedBy[r.GetWinnerId()] = append(earnedBy[r.GetWinnerId()], role.EN.Name)
					if r.GetTieBreak() != (round > 0) {
						t.Errorf("round %d: role %s tie-break = %v", round+1, r.GetRoleId(), r.GetTieBreak())
					}
				}
			}
			st, effects = expire(t, g, st)
		}
		lb := msgs(effects, "")[0].GetLeaderboard()
		for _, s := range lb.GetStandings() {
			if s.GetScore() != total[s.GetPlayerId()]+s.GetDelta() {
				t.Errorf("round %d: %s shows %d, but had %d and earned %d", round+1, s.GetPlayerId(), s.GetScore(), total[s.GetPlayerId()], s.GetDelta())
			}
			total[s.GetPlayerId()] = s.GetScore()
		}
		st, effects = expire(t, g, st)
		if round == defaultRounds-1 {
			fr := msgs(effects, "")[0].GetFinalResult()
			checkFinal(t, fr, total, earnedBy)
		}
	}
	if st.phase != phaseFinal {
		t.Fatalf("three rounds ended in %s", st.phase)
	}
}

func checkFinal(t *testing.T, fr *pb.FinalResult, total map[string]int32, earnedBy map[string][]string) {
	t.Helper()
	if fr.GetEndedEarly() || len(fr.GetStandings()) != 4 || len(fr.GetTitles()) != 4 || len(fr.GetWinnerIds()) == 0 {
		t.Fatalf("final = %v", fr)
	}
	top := fr.GetStandings()[0]
	if !slices.Contains(fr.GetWinnerIds(), top.GetPlayerId()) || top.GetRank() != 1 {
		t.Errorf("winners %v, top of the table %v", fr.GetWinnerIds(), top)
	}
	for _, s := range fr.GetStandings() {
		if s.GetScore() != total[s.GetPlayerId()] {
			t.Errorf("%s ends on %d, the leaderboards said %d", s.GetPlayerId(), s.GetScore(), total[s.GetPlayerId()])
		}
	}
	seen := map[string]bool{}
	for _, title := range fr.GetTitles() {
		var names []string
		for _, r := range title.GetRoles() {
			names = append(names, r.GetName())
		}
		if !slices.Equal(names, earnedBy[title.GetPlayerId()]) {
			t.Errorf("%s's title lists %v, but they earned %v", title.GetPlayerId(), names, earnedBy[title.GetPlayerId()])
		}
		if title.GetTitle() == "" || title.GetFallback() != (len(names) == 0) {
			t.Errorf("title = %v", title)
		}
		if seen[title.GetTitle()] && title.GetFallback() {
			t.Errorf("two players share the stand-in title %q", title.GetTitle())
		}
		seen[title.GetTitle()] = true
	}
}

// TestAPlayerWithNoRolesGetsAStandInTitle ends a match before any role is
// revealed: nobody earned one, so every title is a stand-in and they differ.
func TestAPlayerWithNoRolesGetsAStandInTitle(t *testing.T) {
	g, st := start(t, 12, "")
	_, effects := host(t, g, st, endMsg)
	fr := msgs(effects, "")[0].GetFinalResult()
	seen := map[string]bool{}
	for _, title := range fr.GetTitles() {
		if !title.GetFallback() || len(title.GetRoles()) != 0 || title.GetTitle() == "" || seen[title.GetTitle()] {
			t.Errorf("title = %v", title)
		}
		seen[title.GetTitle()] = true
	}
	if len(fr.GetWinnerIds()) != 0 {
		t.Errorf("nobody scored, yet winners = %v", fr.GetWinnerIds())
	}
}

func TestTheMatchIsPlayedInTheTablesLanguage(t *testing.T) {
	g := newTestGame()
	ps := players(3)
	ps[0].Locale, ps[1].Locale = "fr-CA", "fr"
	st, effects, err := g.Init(ps, nil)
	if err != nil {
		t.Fatal(err)
	}
	tv := msgs(effects, "")[0].GetThemeVotePhase()
	th, _ := themeByID(tv.GetThemes()[0].GetId())
	if tv.GetThemes()[0].GetName() != th.FR.Name {
		t.Errorf("theme name = %q, want the French %q", tv.GetThemes()[0].GetName(), th.FR.Name)
	}
	_, effects = host(t, g, st.(*state), endMsg)
	// The stand-in titles come in French too.
	title := msgs(effects, "")[0].GetFinalResult().GetTitles()[0].GetTitle()
	found := false
	for _, f := range content.FallbackTitles {
		found = found || f.FR == title
	}
	if !found {
		t.Errorf("title %q is not one of the French stand-ins", title)
	}
}

// TestAdvanceLeavesTheOldStateAlone guards the "treat state as read-only"
// rule where it is easiest to break: a handler that forgets to clone.
func TestAdvanceLeavesTheOldStateAlone(t *testing.T) {
	g, st := start(t, 3, "")
	st = toAssign(t, g, st)
	before := fmt.Sprintf("%v %v %v", st.ballots, st.locked, st.points)
	next, _ := act(t, g, st, "p1", saveMsg(rotated(st, 0)))
	next, _ = act(t, g, next, "p1", lockMsg)
	_, _ = ballotAll(t, g, next, unanimous)
	if after := fmt.Sprintf("%v %v %v", st.ballots, st.locked, st.points); after != before {
		t.Errorf("the earlier state changed:\n%s\n%s", before, after)
	}
}

func TestBadPayloadsAreErrorsNotRejections(t *testing.T) {
	g, st := start(t, 3, "")
	if _, _, err := g.Advance(st, game.Event{PlayerID: "p1", Data: []byte("{nope")}); rejectCode(err) != "<other>" {
		t.Errorf("garbage: %v", err)
	}
	empty, _ := protojson.Marshal(&pb.FriendprintClientMessage{})
	if _, _, err := g.Advance(st, game.Event{PlayerID: "p1", Data: empty}); rejectCode(err) != "<other>" {
		t.Errorf("an empty message: %v", err)
	}
	if _, _, err := newTestGame().Init(players(3), []byte("{nope")); err == nil {
		t.Error("garbage options were accepted")
	}
}
