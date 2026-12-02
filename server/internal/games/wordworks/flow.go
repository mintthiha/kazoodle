package wordworks

import (
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// This file is the match's state machine: what ending each phase leads to,
// and what entering each phase tells the room. Every way of moving the match
// on (a clock running out, everyone being done, the host pressing Next) comes
// through endPhase, and every phase is announced by enter, so no path can move
// the match on and forget to say so.

// startRound returns the state for round i: match-level fields carried over
// from s, round-level fields fresh, and the round's answer prompts chosen.
// The new state shares s's match-level maps and writes into asked, so s must
// be a clone the caller owns, used only to make this one.
func (s *state) startRound(i int) *state {
	n := &state{
		roster:     s.roster,
		present:    s.present,
		opts:       s.opts,
		times:      s.times,
		locale:     s.locale,
		seed:       s.seed,
		asked:      s.asked,
		ledger:     s.ledger,
		history:    s.history,
		restarts:   s.restarts,
		endedEarly: s.endedEarly,
		now:        s.now,
		resumes:    s.resumes,

		round:     i,
		phase:     phaseIntro,
		warmups:   make(map[string][]string),
		responses: make(map[responseKey]string),
		spent:     make(map[spentKey]bool),
		drafts:    make(map[string][]string),
		answers:   make(map[string]answer),
		votes:     make(map[string]string),
	}
	n.prompts = pickPrompts(n.category(), n.opts.prompts, n.opts.family, n.asked, n.rng(rngPrompts))
	for _, id := range n.prompts {
		n.asked[id] = true
	}
	return n
}

// endPhase moves the match on from wherever it is, as if the phase's clock had
// run out. It returns the new state and everything the room must be told.
func endPhase(st *state) (*state, []game.Effect) {
	if st.phase == phaseFinal {
		return st, nil // only Finish leaves the final screen
	}

	next := st.clone()
	// Moving on always starts the next clock running, so a pause ends here.
	next.paused, next.left = false, 0
	switch st.phase {
	case phaseIntro:
		next.openWarmup()

	case phaseWarmup:
		next.openPool()

	case phasePool:
		next.openAnswer(0)

	case phaseAnswer:
		next.lockAnswers()
		next.openVote()

	case phaseVote:
		next.settle()

	case phaseResults:
		if next.prompt+1 < len(next.prompts) {
			next.openAnswer(next.prompt + 1)
		} else {
			next.phase = phaseStandings
		}

	case phaseStandings:
		if next.round+1 < rounds {
			next = next.startRound(next.round + 1)
		} else {
			next.phase = phaseFinal
		}
	}
	return next, enter(next)
}

// openWarmup deals every player still here their own icebreakers, none asked
// before this match while there are fresh ones left.
func (s *state) openWarmup() {
	ids := pickPrompts(catWarmup, warmupsEach*len(s.present), s.opts.family, s.asked, s.rng(rngWarmups))
	for i, p := range s.present {
		mine := ids[i*warmupsEach : (i+1)*warmupsEach]
		s.warmups[p] = mine
		for _, id := range mine {
			s.asked[id] = true
		}
	}
	s.phase = phaseWarmup
}

// openPool cuts every warm-up answer into tiles and deals everyone still here
// a pool. Answers from players who have since left still count: their words
// are as good as anyone's, and they keep earning for them.
func (s *state) openPool() {
	var rs []response
	for _, p := range s.roster {
		for i := range s.warmups[p] {
			if text, ok := s.responses[responseKey{p, i}]; ok {
				rs = append(rs, response{player: p, index: i, text: text})
			}
		}
	}
	words := cutWords(rs, s.opts.family, s.locale)
	pools, house := dealPools(words, s.present, s.opts.poolSize, s.opts.poolFloor(), s.locale, s.rng(rngDeal))

	// Fresh maps, never written into after this, so clones can share them.
	tiles := make(map[string]tile, len(words)+len(house))
	for _, t := range words {
		tiles[t.id] = t
	}
	for _, t := range house {
		tiles[t.id] = t
	}
	s.helpers = nil
	if s.opts.helpers {
		for _, t := range helperTiles(s.locale) {
			tiles[t.id] = t
			s.helpers = append(s.helpers, t.id)
		}
	}
	s.tiles, s.pools = tiles, pools

	shown := words
	if len(shown) == 0 {
		shown = house // nobody wrote anything; show what they were dealt instead
	}
	s.words = sampleTexts(shown, sampleWords, s.rng(rngSample))
	s.phase = phasePool
}

// openAnswer opens prompt i for answers. Everything about the previous
// prompt is cleared; the pools stay.
func (s *state) openAnswer(i int) {
	s.prompt = i
	s.drafts = make(map[string][]string)
	s.answers = make(map[string]answer)
	s.order, s.voters = nil, nil
	s.votes = make(map[string]string)
	s.results, s.paid, s.skipped = nil, nil, false
	s.phase = phaseAnswer
}

// newAnswer is a player's answer from these tile ids.
func (s *state) newAnswer(player string, ids []string, auto bool) answer {
	own := make([]string, len(ids))
	copy(own, ids) // the caller's slice may be a decoded message's; keep our own
	return answer{
		author: player,
		tiles:  own,
		text:   joinTiles(s.tileTexts(own), s.locale),
		auto:   auto,
		round:  s.round,
		prompt: s.currentPrompt(),
	}
}

// lockAnswers closes answering. A player still here who never submitted has
// their saved draft submitted for them, when the host allows it and the draft
// is a valid answer; otherwise they have no answer this prompt. When tiles
// are used up, every tile in an answer is then spent for the rest of the
// round (helpers never are).
func (s *state) lockAnswers() {
	if s.opts.autoSubmit {
		for _, p := range s.present {
			if _, done := s.answers[p]; done {
				continue
			}
			draft, ok := s.drafts[p]
			if !ok || s.checkTiles(p, draft, true) != nil {
				continue
			}
			s.answers[p] = s.newAnswer(p, draft, true)
		}
	}
	if s.opts.consume {
		for _, a := range s.answers {
			for _, id := range a.tiles {
				if s.tiles[id].kind != pb.TileKind_TILE_KIND_HELPER {
					s.spent[spentKey{a.author, id}] = true
				}
			}
		}
	}
}

// openVote puts every answer up, in a random order, and lets everyone still
// here vote. With fewer than two answers there is nothing to choose between,
// so the prompt goes straight to its results.
func (s *state) openVote() {
	var authors []string
	for _, p := range s.roster {
		if _, ok := s.answers[p]; ok {
			authors = append(authors, p)
		}
	}
	shuffle(s.rng(rngOrder), authors)
	for i, author := range authors {
		a := s.answers[author]
		a.letter = string(rune('A' + i))
		s.answers[author] = a
	}
	s.order = authors
	if len(authors) < 2 {
		s.skipped = true
		s.settle()
		return
	}
	s.voters = s.present
	s.votes = make(map[string]string)
	s.phase = phaseVote
}

// settle scores the prompt's votes and opens its results. The scored answers
// go into the match's history and the points into its ledger.
func (s *state) settle() {
	list := make([]answer, len(s.order))
	for i, author := range s.order {
		list[i] = s.answers[author]
	}
	scored, paid := scorePrompt(list, s.votes, s.voters, s.tiles, s.opts.scoring, s.round)
	for _, a := range scored {
		s.answers[a.author] = a
	}
	s.results = revealOrder(scored)
	s.paid = paid
	s.ledger = append(s.ledger, paid...)
	s.history = append(s.history, scored...)
	s.phase = phaseResults
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, any private messages that go with it, and
// the phase's clock.
func enter(s *state) []game.Effect {
	switch s.phase {
	case phaseIntro:
		return []game.Effect{game.Send{Msg: roundIntro(s)}, phaseClock(s)}

	case phaseWarmup:
		effects := []game.Effect{game.Send{Msg: warmupPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourWarmup(s, id)})
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phasePool:
		return []game.Effect{game.Send{Msg: poolPhase(s)}, phaseClock(s)}

	case phaseAnswer:
		effects := []game.Effect{game.Send{Msg: answerPhase(s)}}
		for _, id := range s.present {
			if s.hasPool(id) {
				effects = append(effects, game.Send{To: []string{id}, Msg: yourPool(s, id)})
			}
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phaseVote:
		effects := []game.Effect{game.Send{Msg: votePhase(s)}}
		for _, id := range s.voters {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourBallot(s, id)})
		}
		return append(effects, game.Send{Msg: voteProgress(s)}, phaseClock(s))

	case phaseResults:
		return []game.Effect{game.Send{Msg: promptResults(s)}, phaseClock(s)}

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
	case phaseWarmup, phaseAnswer:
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
// warm-up or answer phase.
func (s *state) doneWith(id string) bool {
	switch s.phase {
	case phaseWarmup:
		for i := range s.warmups[id] {
			if _, ok := s.responses[responseKey{id, i}]; !ok {
				return false
			}
		}
		return true
	case phaseAnswer:
		if !s.hasPool(id) {
			return true // dealt nothing, so nothing to build
		}
		_, ok := s.answers[id]
		return ok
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
	case phaseWarmup:
		return s.opts.warmup
	case phasePool:
		return t.pool
	case phaseAnswer:
		return s.opts.answer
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

// phaseClock is the full clock for the phase s is in. Phases a player types
// or builds against get a little more than they show, for a last-second
// submission to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	switch s.phase {
	case phaseWarmup, phaseAnswer:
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
