package meltdown

import (
	"fmt"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
)

// This file is the match's state machine: what ending each phase leads to, and
// what entering each phase tells the room. Every way of moving the match on —
// a clock running out, everyone being done, the host pressing Next — comes
// through endPhase, and every phase is announced by enter, so no path can move
// the match on and forget to say so.

// startRound returns the state for round i: match-level fields carried over
// from s, round-level fields fresh. The new state shares s's match-level maps,
// so it must only be used in place of s (as endPhase does with a clone it
// owns), never alongside it.
func (s *state) startRound(i int) *state {
	return &state{
		roster:         s.roster,
		present:        s.present,
		opts:           s.opts,
		times:          s.times,
		locale:         s.locale,
		seed:           s.seed,
		askedQuestions: s.askedQuestions,
		pairs:          s.pairs,
		seenScenarios:  s.seenScenarios,
		ledger:         s.ledger,
		history:        s.history,

		round:     i,
		phase:     phaseIntro,
		questions: make(map[string]string),
		entries:   make(map[string]entry),
		votes:     make(map[string]string),
	}
}

// endPhase moves the match on from wherever it is, as if the phase's clock had
// run out. It returns the new state and everything the room must be told.
func endPhase(st *state) (*state, []game.Effect) {
	if st.phase == phaseFinal {
		return st, nil // only Finish leaves the final screen
	}

	next := st.clone()
	switch st.phase {
	case phaseIntro:
		if next.isPicture() {
			next.openPick()
		} else {
			next.openAnswer()
		}

	case phaseAnswer:
		next.fillMissingAnswers()
		next.shuffle()

	case phasePick:
		next.fillMissingPicks()
		next.shuffle()

	case phaseShuffle:
		next.phase = phaseTwist

	case phaseTwist:
		next.openVote()

	case phaseVote:
		next.settle()

	case phaseResults:
		next.phase = phaseStandings

	case phaseStandings:
		if next.round+1 < next.opts.rounds {
			next = next.startRound(next.round + 1)
		} else {
			next.phase = phaseFinal
		}
	}
	return next, enter(next)
}

// openAnswer deals every player still here a different question nobody has
// been asked yet this match.
func (s *state) openAnswer() {
	qs := pickQuestions(questionBank, s.opts.family, s.askedQuestions, len(s.present), s.rng(rngQuestions))
	for i, p := range s.present {
		s.questions[p] = qs[i].id
		s.askedQuestions[qs[i].id] = true
	}
	s.phase = phaseAnswer
}

// openPick offers every player still here a few pictures to choose from.
func (s *state) openPick() {
	s.offers = offerPictures(pictureList, s.present, s.opts.pictureChoices, s.rng(rngPictures))
	s.phase = phasePick
}

// fillMissingAnswers gives everyone still here who never answered a stand-in
// answer, so their question still becomes a post and the twister they are
// handed to still has something to do. It also drops the answers of anyone
// who answered and then left: there is no one to show them to as the victim.
func (s *state) fillMissingAnswers() {
	for author := range s.entries {
		if !s.isPresent(author) {
			delete(s.entries, author)
		}
	}
	perm := s.rng(rngFallback).Perm(len(fallbackAnswers))
	for i, p := range s.present {
		if _, ok := s.entries[p]; ok {
			continue
		}
		s.entries[p] = entry{
			round:    s.round,
			author:   p,
			question: s.questions[p],
			answer:   fallbackAnswers[perm[i%len(perm)]].in(s.locale),
			auto:     true,
		}
	}
}

// fillMissingPicks picks a picture for everyone still here who did not, from
// the ones they were offered.
func (s *state) fillMissingPicks() {
	for author := range s.entries {
		if !s.isPresent(author) {
			delete(s.entries, author)
		}
	}
	rng := s.rng(rngAutoPick)
	for _, p := range s.present {
		if _, ok := s.entries[p]; ok {
			continue
		}
		offered := s.offers[p]
		s.entries[p] = entry{round: s.round, author: p, picture: offered[rng.IntN(len(offered))], auto: true}
	}
}

// shuffle hands every entry to another player and picks what each of them is
// asked to make of it. It records the pairings so later rounds can avoid
// them.
func (s *state) shuffle() {
	authors := make([]string, 0, len(s.entries))
	for _, p := range s.present {
		if _, ok := s.entries[p]; ok {
			authors = append(authors, p)
		}
	}
	deal := handOut(authors, s.pairs, s.rng(rngDeal))

	list := textScenarios()
	if s.isPicture() {
		list = photoScenarios()
	}
	// Scenarios are chosen in twister order: the authors' order, mapped
	// through the deal. Iterating the deal map directly would be in Go's
	// random map order, and the same seed could then deal differently.
	twisters := make([]string, 0, len(authors))
	for _, a := range authors {
		if t, ok := deal[a]; ok {
			twisters = append(twisters, t)
		}
	}
	tasks := pickScenarios(list, twisters, s.seenScenarios, s.rng(rngScenarios))

	for _, a := range authors {
		t, ok := deal[a]
		if !ok {
			continue
		}
		e := s.entries[a]
		e.twister = t
		e.scenario = tasks[t].id
		s.entries[a] = e
		s.pairs[pairKey(a, t)]++
		s.seenScenarios[t+"|"+e.scenario] = true
	}
	s.phase = phaseShuffle
}

// openVote puts every twisted entry up as a post, in a random order, and lets
// everyone still here vote. With fewer than two posts there is nothing to
// choose between, so the round goes straight to its results.
func (s *state) openVote() {
	var posts []string
	for _, p := range s.roster {
		if e, ok := s.entries[p]; ok && e.isPost() {
			posts = append(posts, p)
		}
	}
	rng := s.rng(rngPosts)
	rng.Shuffle(len(posts), func(i, j int) { posts[i], posts[j] = posts[j], posts[i] })
	for i, author := range posts {
		e := s.entries[author]
		e.post = string(rune('A' + i))
		s.entries[author] = e
	}
	s.order = posts
	if len(posts) < 2 {
		s.settle()
		return
	}
	s.voters = s.present
	s.votes = make(map[string]string)
	s.phase = phaseVote
}

// settle scores the round's votes and opens its results. The scored entries
// go into the match's history and the points into its ledger.
func (s *state) settle() {
	posts := make([]entry, len(s.order))
	for i, author := range s.order {
		posts[i] = s.entries[author]
	}
	scored, points := scoreRound(posts, s.votes, s.multiplier())
	for _, e := range scored {
		s.entries[e.author] = e
	}
	// Every entry of the round goes into history, posts or not, so the final
	// screen could one day show what never made it; gallery skips them.
	for _, p := range s.roster {
		if e, ok := s.entries[p]; ok {
			s.history = append(s.history, e)
		}
	}
	s.ledger = append(s.ledger, points)
	s.phase = phaseResults
}

// posts is this round's posts, in the order shown.
func (s *state) posts() []entry {
	out := make([]entry, len(s.order))
	for i, author := range s.order {
		out[i] = s.entries[author]
	}
	return out
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, any private messages that go with it, and
// the phase's clock.
func enter(s *state) []game.Effect {
	switch s.phase {
	case phaseIntro:
		return []game.Effect{game.Send{Msg: roundIntro(s)}, phaseClock(s)}

	case phaseAnswer:
		effects := []game.Effect{game.Send{Msg: answerPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourQuestion(s, id)})
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phasePick:
		effects := []game.Effect{game.Send{Msg: pickPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourPictures(s, id)})
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phaseShuffle:
		return []game.Effect{game.Send{Msg: shufflePhase(s)}, phaseClock(s)}

	case phaseTwist:
		effects := []game.Effect{game.Send{Msg: twistPhase(s)}}
		for _, id := range s.present {
			if msg := yourTask(s, id); msg != nil {
				effects = append(effects, game.Send{To: []string{id}, Msg: msg})
			}
		}
		// Nothing to wait for when nobody was handed anything.
		return append(effects, game.Send{Msg: phaseProgress(s)}, waitClock(s, s.allDone()))

	case phaseVote:
		effects := []game.Effect{game.Send{Msg: votePhase(s)}}
		for _, id := range s.voters {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourBallot(s, id)})
		}
		return append(effects, game.Send{Msg: voteProgress(s)}, phaseClock(s))

	case phaseResults:
		return []game.Effect{game.Send{Msg: roundResults(s)}, phaseClock(s)}

	case phaseStandings:
		return []game.Effect{game.Send{Msg: leaderboard(s)}, phaseClock(s)}

	case phaseFinal:
		// No clock: the final screen stays up until the host sends Finish.
		return []game.Effect{game.Send{Msg: finalResult(s)}}

	default:
		return nil
	}
}

// allDone reports whether nobody still here has anything left to do in this
// phase, so it can end early. Phases that wait on nobody report false: they
// simply run their clock.
func (s *state) allDone() bool {
	switch s.phase {
	case phaseAnswer, phasePick, phaseTwist:
		for _, id := range s.present {
			if !s.doneWith(id) {
				return false
			}
		}
		return true
	case phaseVote:
		for _, id := range s.voters {
			if _, voted := s.votes[id]; !voted && s.isPresent(id) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// doneWith reports whether a player has nothing left to do in the current
// answer, pick or twist phase.
func (s *state) doneWith(id string) bool {
	switch s.phase {
	case phaseAnswer, phasePick:
		_, ok := s.entries[id]
		return ok
	case phaseTwist:
		task, ok := s.taskOf(id)
		return !ok || task.isPost()
	default:
		return true
	}
}

// shown is how long the phase s is in lasts, as players are told it.
func (s *state) shown() time.Duration {
	if s.times.override > 0 {
		return s.times.override
	}
	t := s.times
	switch s.phase {
	case phaseIntro:
		return t.intro
	case phaseAnswer:
		return s.opts.answer
	case phasePick:
		return t.pick
	case phaseShuffle:
		return t.shuffle
	case phaseTwist:
		return s.opts.twist
	case phaseVote:
		return s.opts.vote
	case phaseResults:
		return t.results + t.resultsEach*time.Duration(len(s.order))
	case phaseStandings:
		return t.standings
	default:
		return 0
	}
}

// tag names the clock of the phase the state is in. Every phase happens at
// most once a round, so the round and phase are enough. A timer that comes
// back with any other tag belongs to a phase already over and is ignored.
func (s *state) tag() string {
	return fmt.Sprintf("r%d:%s", s.round, s.phase)
}

// phaseClock is the full clock for the phase s is in. Phases a player types
// or taps against get a little more than they show, for the phone's
// last-second submission to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	switch s.phase {
	case phaseAnswer, phasePick, phaseTwist:
		d += s.times.grace
	}
	return game.Timer{After: d, Tag: s.tag()}
}

// waitClock is the clock effect on entering a phase that may have nothing to
// wait for: the short settle when nobody has anything to do, else the full
// clock.
func waitClock(s *state, done bool) game.Effect {
	if done {
		return game.Timer{After: s.times.settle, Tag: s.tag()}
	}
	return phaseClock(s)
}

// keepOrSettle is the clock effect after anything someone hands in, or a
// departure: leave the phase's clock running while anyone still has something
// to do, or cut it short when nobody does.
//
// KeepTimer matters here. The room cancels its clock after any event that
// does not say otherwise, and these are phase-wide deadlines: one must not
// restart every time somebody hands something in, or the last person to do so
// decides how long everyone has.
func keepOrSettle(s *state) game.Effect {
	if s.allDone() {
		return game.Timer{After: s.times.settle, Tag: s.tag()}
	}
	return game.KeepTimer{}
}
