package lastcall

import (
	"fmt"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// This file is the match's state machine: what ending each phase leads to,
// and what entering each phase tells the room. Every way of moving the match
// on (a clock running out, everyone being done, the host pressing Next) comes
// through endPhase, and every phase is announced by enter, so no path can move
// the match on and forget to say so.

// endPhase moves the match on from wherever it is, as if the phase's clock had
// run out. It returns the new state and everything the room must be told.
func endPhase(st *state) (*state, []game.Effect) {
	if st.phase == phaseOver {
		return st, nil // only Finish leaves the final screen
	}

	next := st.clone()
	// Moving on always starts the next clock running, so a pause ends here.
	next.paused, next.left = false, 0
	switch st.phase {
	case phaseIntro:
		next.openQuestion()

	case phaseQuestion:
		next.closeQuestion()

	case phaseReveal:
		if len(next.atRisk) > 0 {
			next.openFloor()
		} else {
			next.openResults()
		}

	case phaseFloorIntro:
		if len(next.floor.risk) == 0 {
			next.openResults() // everyone at risk has left
		} else {
			next.phase = phaseFloor
		}

	case phaseFloor:
		if !next.nextStep() {
			next.closeFloor()
		}

	case phaseFloorReveal:
		next.openResults()

	case phaseResults:
		switch next.after() {
		case afterQuestion:
			next.openQuestion()
		case afterShowdown:
			next.openShowdown()
		case afterEscape:
			next.openEscape()
		}

	case phaseEscapeIntro:
		next.openTurn()

	case phaseEscape:
		next.closeTurn()

	case phaseEscapeResults:
		if next.ending != pb.Ending_ENDING_UNSPECIFIED {
			next.phase = phaseOver
		} else {
			next.openTurn()
		}
	}
	return next, enter(next)
}

// openQuestion begins the next round with a fresh trivia question.
func (s *state) openQuestion() {
	s.round++
	s.phase = phaseQuestion
	q := pickQuestion(s.round, s.asked, s.categories, s.rng(rngQuestion))
	s.asked[q.ID] = true
	s.categories = append(s.categories, q.Category)

	d := dealt{id: q.ID}
	for i, from := range s.rng(rngAnswers).Perm(len(q.Answers)) {
		d.answers = append(d.answers, q.Answers[from].in(s.locale))
		if from == 0 { // the content lists the right answer first
			d.correct = i
		}
	}
	s.question = d
	s.picks = make(map[string]int)
	s.reason, s.atRisk = pb.FloorReason_FLOOR_REASON_NONE, nil
	s.floor, s.revived = nil, ""
}

// closeQuestion marks the question, pays for the right answers, and decides
// who goes to the Killing Floor: the living who were wrong, or all the living
// once they have been right too many rounds in a row.
func (s *state) closeQuestion() {
	var wrong []string
	for _, id := range s.present {
		p := s.players[id]
		p.asked++
		pick, answered := s.picks[id]
		if answered && pick == s.question.correct {
			p.correct++
			p.money += rewardTrivia
		} else if p.alive {
			wrong = append(wrong, id)
		}
		s.players[id] = p
	}

	living := s.living()
	switch {
	case len(wrong) > 0:
		s.safeRuns = 0
		s.reason, s.atRisk = pb.FloorReason_FLOOR_REASON_WRONG, wrong
	case len(living) > 0:
		s.safeRuns++
		if s.safeRuns >= safeLimit(len(s.roster)) {
			s.safeRuns = 0
			s.reason, s.atRisk = pb.FloorReason_FLOOR_REASON_STREAK, living
		}
	}
	s.phase = phaseReveal
}

// openResults shows the leaderboard. If nobody is left alive, the richest
// ghost is brought back, so there is always someone for the show to threaten
// and a body for the Escape.
func (s *state) openResults() {
	s.floor = nil
	s.atRisk = nil
	s.revived = ""
	s.revive()
	s.phase = phaseResults
}

// revive brings the richest ghost back if nobody is alive.
func (s *state) revive() {
	if len(s.living()) == 0 {
		s.revived = s.richest(s.present)
		s.setAlive(s.revived, true)
	}
}

// what follows a round's results.
type afterRound int

const (
	afterQuestion afterRound = iota
	afterShowdown
	afterEscape
)

// after decides where a round leads: the Escape once one player is alive and
// enough rounds have been played, or once the rounds have run out. If several
// are still alive by then, the Showdown picks the one who runs.
func (s *state) after() afterRound {
	living := len(s.living())
	switch {
	case living == 1 && s.round >= s.opts.minRounds:
		return afterEscape
	case s.round < s.opts.maxRounds:
		return afterQuestion
	case living > 1 && !s.showdown:
		return afterShowdown
	default:
		return afterEscape
	}
}

// openShowdown sends everyone still alive to one last challenge that only one
// of them walks out of. They go in leaderboard order, so a dead heat goes to
// the richer player.
func (s *state) openShowdown() {
	s.showdown = true
	living := s.living()
	slices.SortFunc(living, func(a, b string) int {
		if s.ahead(a, b) {
			return -1
		}
		return 1
	})
	s.reason, s.atRisk = pb.FloorReason_FLOOR_REASON_SHOWDOWN, living
	s.openFloor()
}

// openEscape puts everyone on the track: the survivor ahead, the ghosts behind
// them by money.
func (s *state) openEscape() {
	s.revive() // the last one alive may have left during the results
	body := s.richest(s.living())
	ghosts := without(s.present, body)
	slices.SortFunc(ghosts, func(a, b string) int {
		if s.ahead(a, b) {
			return -1
		}
		return 1
	})
	s.run = startRace(body, ghosts)
	s.phase = phaseEscapeIntro
}

// openTurn begins the next turn of the race with a category not used yet.
func (s *state) openTurn() {
	s.phase = phaseEscape
	s.run.turn++
	r := s.rng(rngCategory)
	cat := content.escape[0]
	for _, i := range r.Perm(len(content.escape)) {
		cat = content.escape[i]
		if !s.asked["escape:"+cat.ID] {
			break
		}
	}
	s.asked["escape:"+cat.ID] = true
	s.run.category = cat
	s.run.options = dealOptions(cat, s.rng(rngOptions))
	s.run.picks = make(map[string][]int32)
}

// closeTurn moves everyone, pays for the perfect answers, and notes whether
// that ended the match.
func (s *state) closeTurn() {
	s.run.playTurn(s.present, s.ahead)
	for _, m := range s.run.last.moves {
		if m.perfect {
			s.pay(m.player, rewardCategory)
		}
	}
	s.syncBodies()
	s.winner, s.ending = s.run.verdict(s.present, s.ahead)
	s.phase = phaseEscapeResults
}

// syncBodies makes the leaderboard's alive marks agree with the race, where
// the body may have changed hands.
func (s *state) syncBodies() {
	for _, id := range s.present {
		s.setAlive(id, id == s.run.body)
	}
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, any private messages that go with it, and
// the phase's clock.
func enter(s *state) []game.Effect {
	switch s.phase {
	case phaseIntro:
		return []game.Effect{game.Send{Msg: matchIntro(s)}, phaseClock(s)}

	case phaseQuestion:
		return []game.Effect{game.Send{Msg: questionPhase(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}

	case phaseReveal:
		return []game.Effect{game.Send{Msg: questionReveal(s)}, phaseClock(s)}

	case phaseFloorIntro:
		return []game.Effect{game.Send{Msg: floorIntro(s)}, phaseClock(s)}

	case phaseFloor:
		return append(enterStep(s), phaseClock(s))

	case phaseFloorReveal:
		return []game.Effect{game.Send{Msg: floorReveal(s)}, phaseClock(s)}

	case phaseResults:
		return []game.Effect{game.Send{Msg: roundResults(s)}, phaseClock(s)}

	case phaseEscapeIntro:
		return []game.Effect{game.Send{Msg: escapeIntro(s)}, phaseClock(s)}

	case phaseEscape:
		return []game.Effect{game.Send{Msg: escapeQuestion(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}

	case phaseEscapeResults:
		return []game.Effect{game.Send{Msg: escapeResults(s)}, phaseClock(s)}

	case phaseOver:
		// No clock: the final screen stays up until the host sends Finish.
		return []game.Effect{game.Send{Msg: gameOver(s)}}

	default:
		panic(fmt.Sprintf("lastcall: entering unknown phase %d", s.phase)) // a bug in endPhase
	}
}

// enterStep announces one step of a challenge, with the private messages that
// belong to it: everyone's first sum, or which entry on the ballot is theirs.
func enterStep(s *state) []game.Effect {
	f := s.floor
	effects := []game.Effect{game.Send{Msg: floorStep(s)}}
	if f.kind == pb.Challenge_CHALLENGE_SUMS {
		for _, id := range f.risk {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourSum(f, id, s.now)})
		}
	}
	if f.at(pb.Step_STEP_VOTE) {
		for _, e := range f.ballot {
			effects = append(effects, game.Send{To: []string{e.author}, Msg: yourEntry(e.id)})
		}
	}
	return append(effects, game.Send{Msg: progress(s)})
}

// actors is who the current phase is waiting for. A phase that waits on nobody
// has none: it simply runs its clock.
func (s *state) actors() []string {
	switch s.phase {
	case phaseQuestion:
		return s.present
	case phaseFloor:
		return s.floor.actors(s.present)
	case phaseEscape:
		var out []string
		for _, id := range s.present {
			if s.run.running(id) {
				out = append(out, id)
			}
		}
		return out
	default:
		return nil
	}
}

// finished reports whether one of the phase's actors has done their part.
func (s *state) finished(id string) bool {
	var done bool
	switch s.phase {
	case phaseQuestion:
		_, done = s.picks[id]
	case phaseFloor:
		return s.floor.finished(id)
	case phaseEscape:
		_, done = s.run.picks[id]
	}
	return done
}

// allDone reports whether the phase can end early: it waits for players, and
// every one of them is done. A step whose last actor has left has nobody to
// wait for, so it is done too; the memory pattern never has any, and must
// stay up for its whole time.
func (s *state) allDone() bool {
	switch s.phase {
	case phaseQuestion, phaseEscape:
	case phaseFloor:
		if s.floor.at(pb.Step_STEP_WATCH) {
			return false
		}
	default:
		return false
	}
	return !slices.ContainsFunc(s.actors(), func(id string) bool { return !s.finished(id) })
}

// shown is how long the phase s is in lasts, as players are told it.
func (s *state) shown() time.Duration {
	t := s.times
	if t.override > 0 {
		return t.override
	}
	switch s.phase {
	case phaseIntro:
		return t.intro
	case phaseQuestion:
		return s.opts.question
	case phaseReveal:
		return t.reveal
	case phaseFloorIntro:
		return t.floorIntro
	case phaseFloor:
		return s.floor.current().time
	case phaseFloorReveal:
		return t.floorReveal + t.floorRevealEach*time.Duration(len(s.outcome.results))
	case phaseResults:
		return t.results
	case phaseEscapeIntro:
		return t.escapeIntro
	case phaseEscape:
		return t.escape
	case phaseEscapeResults:
		return t.escapeResults
	default:
		return 0
	}
}

// phaseClock is the full clock for the phase s is in. Phases a player acts
// against get a little more than they show, for a last-second answer to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	if len(s.actors()) > 0 {
		d += s.times.grace
	}
	return s.arm(d)
}

// keepOrSettle is the clock effect after anything someone hands in, or a
// departure: leave the phase's clock running while anyone still has something
// to do, or cut it short when nobody does. A paused clock stays paused:
// moving on is the host's call then.
//
// KeepTimer matters here. The room cancels its clock after any event that does
// not say otherwise, and these are phase-wide deadlines: one must not restart
// every time somebody hands something in, or the last person to do so decides
// how long everyone has.
func keepOrSettle(s *state) game.Effect {
	if !s.paused && s.allDone() {
		return s.arm(s.times.settle)
	}
	return game.KeepTimer{}
}
