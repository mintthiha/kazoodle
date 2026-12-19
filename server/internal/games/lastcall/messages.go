package lastcall

import (
	"math"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// The builders below turn state into wire messages. Two rules hold for all of
// them, and they are why each one only reads the fields it does:
//
//   - A broadcast never carries a choice, or an answer, before its reveal. Who
//     has acted is public; what they did is not.
//   - A private message only tells a player about themselves.

// secs is a duration as whole seconds for a phone's countdown, rounded up so
// a clock with half a second left still shows 1.
func secs(d time.Duration) int32 {
	return int32(math.Ceil(d.Seconds()))
}

func matchIntro(s *state) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_MatchIntro{MatchIntro: &pb.MatchIntro{
		PlayerIds: slices.Clone(s.present),
		MinRounds: int32(s.opts.minRounds),
		MaxRounds: int32(s.opts.maxRounds),
		Seconds:   secs(s.shown()),
		Line:      s.line(cueIntro),
	}}}
}

func questionPhase(s *state) *pb.LastcallServerMessage {
	q := content.byID[s.question.id]
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_QuestionPhase{QuestionPhase: &pb.QuestionPhase{
		Round:      int32(s.round),
		MaxRounds:  int32(s.opts.maxRounds),
		Category:   content.categories[q.Category].in(s.locale),
		Difficulty: int32(q.Difficulty),
		Question:   q.Prompt.in(s.locale),
		Answers:    slices.Clone(s.question.answers),
		Seconds:    secs(s.shown()),
		Line:       s.line(cueQuestion),
	}}}
}

// progress is who the phase is waiting on and who is done, in join order so it
// reads the same on every screen.
func progress(s *state) *pb.LastcallServerMessage {
	p := &pb.Progress{}
	for _, id := range s.actors() {
		if s.finished(id) {
			p.DoneIds = append(p.DoneIds, id)
		} else {
			p.WaitingIds = append(p.WaitingIds, id)
		}
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_Progress{Progress: p}}
}

func yourPick(answer int) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_YourPick{YourPick: &pb.YourPick{Answer: int32(answer)}}}
}

func questionReveal(s *state) *pb.LastcallServerMessage {
	r := &pb.QuestionReveal{
		Correct:     int32(s.question.correct),
		Explanation: content.byID[s.question.id].Explanation.in(s.locale),
		Reward:      rewardTrivia,
		Reason:      s.reason,
		AtRiskIds:   slices.Clone(s.atRisk),
		Seconds:     secs(s.shown()),
	}
	for _, id := range s.present {
		pick := &pb.QuestionReveal_Pick{PlayerId: id, Answer: -1}
		if a, ok := s.picks[id]; ok {
			pick.Answer = int32(a)
			pick.Correct = a == s.question.correct
		}
		r.Picks = append(r.Picks, pick)
	}
	switch s.reason {
	case pb.FloorReason_FLOOR_REASON_WRONG:
		r.Line = s.line(cueWrong)
	case pb.FloorReason_FLOOR_REASON_STREAK:
		r.Line = s.line(cueStreak)
	default:
		r.Line = s.line(cueRight)
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_QuestionReveal{QuestionReveal: r}}
}

func floorIntro(s *state) *pb.LastcallServerMessage {
	says := cueFloor
	if s.floor.showdown {
		says = cueShowdown
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_FloorIntro{FloorIntro: &pb.FloorIntro{
		Challenge: s.floor.kind,
		Reason:    s.reason,
		AtRiskIds: slices.Clone(s.floor.risk),
		Seconds:   secs(s.shown()),
		Line:      s.line(says),
		Target:    int32(s.floor.target),
	}}}
}

// floorStep is one step of a challenge. The lit tiles are only ever sent while
// they are meant to be seen, so a phone has nothing to peek at afterwards.
func floorStep(s *state) *pb.LastcallServerMessage {
	f := s.floor
	st := &pb.FloorStep{
		Challenge: f.kind,
		Step:      f.current().kind,
		Seconds:   secs(s.shown()),
		AtRiskIds: slices.Clone(f.risk),
		Glasses:   int32(f.glasses),
		Grid:      int32(f.grid),
		LitCount:  int32(len(f.lit)),
		Letters:   slices.Clone(f.letters),
		Prompt:    f.prompt,
		Pot:       int32(f.pot),
		Target:    int32(f.target),
		Bets:      f.takesBets(),
	}
	if f.at(pb.Step_STEP_WATCH) {
		st.Lit = slices.Clone(f.lit)
	}
	switch f.kind {
	case pb.Challenge_CHALLENGE_QUIP:
		st.MaxLength = maxQuipLength
	case pb.Challenge_CHALLENGE_GREED:
		st.Least, st.Most, st.Increment = greedLeast, greedMost, greedStep
	}
	if f.at(pb.Step_STEP_VOTE) {
		for _, e := range f.ballot {
			st.Entries = append(st.Entries, f.wireEntry(e))
		}
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_FloorStep{FloorStep: st}}
}

// yourMove echoes what a player did. A drawing is left out: the phone that
// made it has it, and sending it back would only cost them the upload twice.
func yourMove(mv *pb.FloorMove) *pb.LastcallServerMessage {
	if _, ok := mv.GetMove().(*pb.FloorMove_Drawing); ok {
		mv = &pb.FloorMove{Move: &pb.FloorMove_Drawing{Drawing: &pb.Drawing{}}}
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_YourMove{YourMove: &pb.YourMove{Move: mv}}}
}

// yourSum is the one sum a player has to do now. They are never sent the next
// one early.
func yourSum(f *floor, id string, now time.Time) *pb.LastcallServerMessage {
	run := f.runs[id]
	ys := &pb.YourSum{Index: int32(run.index), Correct: int32(run.correct)}
	if run.index >= len(f.sums) {
		ys.Finished = true
	} else {
		ys.Text = f.sums[run.index].text
		ys.Choices = slices.Clone(f.sums[run.index].choices)
		if !run.lockedUntil.IsZero() {
			ys.LockedMs = int32(max(run.lockedUntil.Sub(now), 0).Milliseconds())
		}
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_YourSum{YourSum: ys}}
}

func yourEntry(id string) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_YourEntry{YourEntry: &pb.YourEntry{EntryId: id}}}
}

func floorReveal(s *state) *pb.LastcallServerMessage {
	f, out := s.floor, s.outcome
	says := cueDeaths
	if out.deaths == 0 {
		says = cueNobodyDied
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_FloorReveal{FloorReveal: &pb.FloorReveal{
		Challenge:  f.kind,
		Reason:     s.reason,
		Results:    out.results,
		Poisonings: out.poisonings,
		Bets:       out.bets,
		Lit:        slices.Clone(f.lit),
		Grid:       int32(f.grid),
		BestWord:   out.bestWord,
		HouseChose: out.houseChose,
		Prompt:     f.prompt,
		Seconds:    secs(s.shown()),
		Line:       s.line(says),
	}}}
}

func roundResults(s *state) *pb.LastcallServerMessage {
	says := cueResults
	if s.revived != "" {
		says = cueRevived
	}
	after := s.after()
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_RoundResults{RoundResults: &pb.RoundResults{
		Round:        int32(s.round),
		MaxRounds:    int32(s.opts.maxRounds),
		Standings:    s.standings(),
		RevivedId:    s.revived,
		ShowdownNext: after == afterShowdown,
		EscapeNext:   after == afterEscape,
		Seconds:      secs(s.shown()),
		Line:         s.line(says),
	}}}
}

// wireRunners is everyone on the track, in join order.
func wireRunners(s *state) []*pb.Runner {
	if s.run == nil {
		return nil
	}
	var out []*pb.Runner
	for _, id := range s.present {
		if r, ok := s.run.runners[id]; ok {
			out = append(out, &pb.Runner{
				PlayerId: id,
				Alive:    id == s.run.body,
				Distance: int32(r.distance),
				Caught:   r.caught,
			})
		}
	}
	return out
}

func escapeIntro(s *state) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_EscapeIntro{EscapeIntro: &pb.EscapeIntro{
		Runners: wireRunners(s),
		Length:  trackLength,
		Seconds: secs(s.shown()),
		Line:    s.line(cueEscape),
	}}}
}

func escapeQuestion(s *state) *pb.LastcallServerMessage {
	q := &pb.EscapeQuestion{
		Turn:     int32(s.run.turn),
		Category: s.run.category.Name.in(s.locale),
		Seconds:  secs(s.shown()),
		Runners:  wireRunners(s),
		Dark:     int32(s.run.dark),
		DarkStep: int32(darkStep(s.run.turn)),
	}
	for _, o := range s.run.options {
		q.Options = append(q.Options, o.text.in(s.locale))
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_EscapeQuestion{EscapeQuestion: q}}
}

func yourSelection(selected []int32) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_YourSelection{YourSelection: &pb.YourSelection{Selected: selected}}}
}

func escapeResults(s *state) *pb.LastcallServerMessage {
	last := s.run.last
	r := &pb.EscapeResults{
		Turn:      int32(s.run.turn),
		Category:  s.run.category.Name.in(s.locale),
		ThiefId:   last.thief,
		VictimId:  last.victim,
		CaughtIds: slices.Clone(last.caught),
		Dark:      int32(s.run.dark),
		Runners:   wireRunners(s),
		Seconds:   secs(s.shown()),
	}
	for _, o := range s.run.options {
		r.Options = append(r.Options, &pb.EscapeResults_Option{Text: o.text.in(s.locale), Belongs: o.belongs})
	}
	for _, m := range last.moves {
		mv := &pb.EscapeResults_Move{PlayerId: m.player, Submitted: m.submitted, Selected: m.selected, Gained: int32(m.gained)}
		if m.perfect {
			mv.Money = rewardCategory
		}
		r.Moves = append(r.Moves, mv)
	}
	switch {
	case last.thief != "":
		r.Line = s.line(cueSteal)
	case len(last.caught) > 0:
		r.Line = s.line(cueDark)
	default:
		r.Line = s.line(cueRun)
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_EscapeResults{EscapeResults: r}}
}

func gameOver(s *state) *pb.LastcallServerMessage {
	says := cueEarly
	switch s.ending {
	case pb.Ending_ENDING_ESCAPED:
		says = cueEscaped
	case pb.Ending_ENDING_DARK:
		says = cueDarkEnd
	}
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_GameOver{GameOver: &pb.GameOver{
		WinnerId:  s.winner,
		Ending:    s.ending,
		Standings: s.standings(),
		Runners:   wireRunners(s),
		Line:      s.line(says),
	}}}
}

func paused(left time.Duration) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_Paused{Paused: &pb.Paused{Seconds: secs(left)}}}
}

func resumed(left time.Duration) *pb.LastcallServerMessage {
	return &pb.LastcallServerMessage{Body: &pb.LastcallServerMessage_Resumed{Resumed: &pb.Resumed{Seconds: secs(left)}}}
}
