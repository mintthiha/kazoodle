package shirts

import (
	"fmt"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

// This file is the match's state machine: what ending each phase leads to, and
// what entering each phase tells the room. Every way of moving the match on —
// a clock running out, everyone being done, the host pressing Next — comes
// through endPhase, and every phase is announced by enter, so no path can move
// the match on and forget to say so.

// startRound returns the state for round i: match-level fields carried over
// from s, round-level fields fresh. s is not modified, but the new state shares
// s's match-level maps, so it must only be used in place of s (as endPhase
// does with a clone it owns), never alongside it.
func (s *state) startRound(i int) *state {
	return &state{
		roster:   s.roster,
		present:  s.present,
		rounds:   s.rounds,
		seed:     s.seed,
		times:    s.times,
		art:      s.art,
		slogans:  s.slogans,
		used:     s.used,
		shirts:   s.shirts,
		winners:  s.winners,
		best:     s.best,
		bestID:   s.bestID,
		finalWon: s.finalWon,

		round:     i,
		phase:     phaseIntro,
		drawn:     make(map[string]int),
		written:   make(map[string][]string),
		doneWrite: make(map[string]bool),
		designed:  make(map[string]string),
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
		if next.isFinal() {
			next.openShowdown(next.finalists())
		} else {
			next.phase = phaseDraw
		}

	case phaseDraw:
		next.phase = phaseSlogans

	case phaseSlogans:
		next.dealHands()
		next.phase = phaseDesign

	case phaseDesign:
		next.autoDesign()
		next.openShowdown(next.roundOrder())

	case phaseGallery:
		next.openBattle()

	case phaseBattle:
		next.settleBattle()
		next.phase = phaseBattleResult

	case phaseBattleResult:
		// After a tie the showdown is not over and has its rematch flag set,
		// so this opens the rematch.
		if next.show.over() {
			next.crown()
		} else {
			next.openBattle()
		}

	case phaseRoundWinner:
		next = next.afterRound()
	}
	return next, enter(next)
}

// dealHands pools every card not yet printed on a shirt — this round's, and
// what earlier rounds left over — and deals each player a hand from it.
func (s *state) dealHands() {
	var art, words []card
	for id, c := range s.art {
		if !s.used[id] {
			art = append(art, card{id: id, author: c.author})
		}
	}
	for id, c := range s.slogans {
		if !s.used[id] {
			words = append(words, card{id: id, author: c.author})
		}
	}
	// Map iteration order is random in Go, on purpose, so sort before the
	// deal: otherwise the same seed could deal differently.
	byID := func(a, b card) int { return compareIDs(a.id, b.id) }
	slices.SortFunc(art, byID)
	slices.SortFunc(words, byID)

	p := s.plan()
	artHands := deal(s.present, art, p.handArt, s.rng(rngDealArt))
	textHands := deal(s.present, words, p.handSlogan, s.rng(rngDealText))
	s.hands = make(map[string]hand, len(s.present))
	for _, id := range s.present {
		s.hands[id] = hand{art: artHands[id], slogans: textHands[id]}
	}
}

// autoDesign puts a shirt together for every player still here who had cards
// but never sent a design: their first drawing and first slogan, on the
// default layout. A missing design should cost that player their say in how
// the shirt looks, not take the cards other people made out of the round.
func (s *state) autoDesign() {
	for _, p := range s.present {
		h := s.hands[p]
		if _, done := s.designed[p]; done || (len(h.art) == 0 && len(h.slogans) == 0) {
			continue
		}
		s.makeShirt(p, first(h.art), first(h.slogans), defaultLayout())
	}
}

// makeShirt records a finished shirt and prints its cards, so they are not
// dealt again.
func (s *state) makeShirt(designer, artID, sloganID string, layout *pb.Layout) shirt {
	sh := shirt{
		id:       fmt.Sprintf("t%d", len(s.shirts)+1),
		round:    s.round,
		designer: designer,
		artID:    artID,
		sloganID: sloganID,
		layout:   layout,
	}
	s.shirts = append(s.shirts, sh)
	if artID != "" {
		s.used[artID] = true
	}
	if sloganID != "" {
		s.used[sloganID] = true
	}
	s.designed[designer] = sh.id
	return sh
}

// roundOrder is this round's shirts in a random order: the order they come on
// stage.
func (s *state) roundOrder() []string {
	var order []string
	for _, sh := range s.shirts {
		if sh.round == s.round {
			order = append(order, sh.id)
		}
	}
	rng := s.rng(rngOrder)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	return order
}

// finalists are the round winners, in round order: round 1's winner starts on
// stage and round 2's challenges it.
func (s *state) finalists() []string {
	var out []string
	for _, w := range s.winners {
		if w.shirtID != "" {
			out = append(out, w.shirtID)
		}
	}
	return out
}

// openShowdown starts a gauntlet over these shirts. Fewer than two means no
// battles, so it goes straight to naming the winner, if any.
func (s *state) openShowdown(order []string) {
	s.show = newShowdown(order)
	if len(order) < 2 {
		s.crown()
		return
	}
	s.phase = phaseGallery
}

// openBattle opens a vote between the shirt on stage and the next challenger.
// Everyone still here votes, the shirts' makers included.
func (s *state) openBattle() {
	s.phase = phaseBattle
	s.voters = s.present
	s.votes = make(map[string]string)
}

// settleBattle counts the open battle's votes and moves the showdown on.
func (s *state) settleBattle() {
	champion, challenger := s.show.champion, s.show.challenger()
	tally := make(map[string]int)
	for _, id := range s.votes {
		tally[id]++
	}
	number := s.show.battle()
	var out outcome
	s.show, out = s.show.settle(tally[champion], tally[challenger])
	s.last = battleRecord{
		number:          number,
		champion:        champion,
		challenger:      challenger,
		championVotes:   tally[champion],
		challengerVotes: tally[challenger],
		out:             out,
	}
	if !out.tied && out.streak > s.best {
		s.best, s.bestID = out.streak, out.winner
	}
}

// crown records the showdown's last shirt standing as the round's winner.
func (s *state) crown() {
	s.winners = append(s.winners, roundRecord{
		round:   s.round,
		shirtID: s.show.champion,
		wins:    s.show.wins[s.show.champion],
	})
	if s.isFinal() {
		s.finalWon = true
	}
	s.phase = phaseRoundWinner
}

// afterRound is what follows a round winner: the next creation round, the
// final, or the end. The final only happens with two creation rounds and two
// round winners to put in it.
func (s *state) afterRound() *state {
	switch {
	case s.isFinal():
		s.phase = phaseFinal
		return s
	case s.round+1 < s.rounds:
		return s.startRound(s.round + 1)
	case len(s.finalists()) >= 2:
		return s.startRound(s.rounds)
	default:
		s.phase = phaseFinal
		return s
	}
}

// champion is the match's winning shirt: the final's winner, or with no final,
// the latest round winner. "" when nobody made a shirt.
func (s *state) champion() string {
	for i := len(s.winners) - 1; i >= 0; i-- {
		if id := s.winners[i].shirtID; id != "" {
			return id
		}
	}
	return ""
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, any private messages that go with it, and
// the phase's clock.
func enter(s *state) []game.Effect {
	switch s.phase {
	case phaseIntro:
		return []game.Effect{game.Send{Msg: roundIntro(s)}, phaseClock(s)}

	case phaseDraw:
		effects := []game.Effect{game.Send{Msg: drawPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourDrawing(s, id, nil)})
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phaseSlogans:
		effects := []game.Effect{game.Send{Msg: sloganPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourSlogan(s, id)})
		}
		return append(effects, game.Send{Msg: phaseProgress(s)}, phaseClock(s))

	case phaseDesign:
		effects := []game.Effect{game.Send{Msg: designPhase(s)}}
		for _, id := range s.present {
			effects = append(effects, game.Send{To: []string{id}, Msg: yourHand(s, id)})
		}
		effects = append(effects, game.Send{Msg: phaseProgress(s)})
		// Nothing to wait for when nobody was dealt anything.
		return append(effects, waitClock(s, s.allDone()))

	case phaseGallery:
		return []game.Effect{game.Send{Msg: gallery(s)}, phaseClock(s)}

	case phaseBattle:
		return []game.Effect{
			game.Send{Msg: battlePhase(s)},
			game.Send{Msg: voteProgress(s)},
			waitClock(s, s.allDone()),
		}

	case phaseBattleResult:
		return []game.Effect{game.Send{Msg: battleResult(s)}, phaseClock(s)}

	case phaseRoundWinner:
		var effects []game.Effect
		if len(s.show.order) < 2 {
			// No gallery was shown, so screens have not seen this shirt yet.
			effects = append(effects, game.Send{Msg: gallery(s)})
		}
		return append(effects, game.Send{Msg: roundWinner(s)}, phaseClock(s))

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
	p := s.plan()
	switch s.phase {
	case phaseDraw:
		for _, id := range s.present {
			if s.drawn[id] < p.drawings {
				return false
			}
		}
		return true
	case phaseSlogans:
		for _, id := range s.present {
			if !s.doneWrite[id] {
				return false
			}
		}
		return true
	case phaseDesign:
		for _, id := range s.present {
			if !s.designDone(id) {
				return false
			}
		}
		return true
	case phaseBattle:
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

// designDone reports whether a player has nothing left to do in design: they
// made their shirt, or were dealt nothing to make one from.
func (s *state) designDone(id string) bool {
	if _, ok := s.designed[id]; ok {
		return true
	}
	h := s.hands[id]
	return len(h.art) == 0 && len(h.slogans) == 0
}

// shown is how long the phase s is in lasts, as players are told it.
func (s *state) shown() time.Duration {
	t := s.times
	switch s.phase {
	case phaseIntro:
		return t.intro
	case phaseDraw:
		return t.perDrawing * time.Duration(s.plan().drawings)
	case phaseSlogans:
		return t.slogans
	case phaseDesign:
		return t.design
	case phaseGallery:
		return t.gallery
	case phaseBattle:
		if s.show.rematch {
			return t.rematch
		}
		return t.battle
	case phaseBattleResult:
		return t.result
	case phaseRoundWinner:
		return t.roundWinner
	default:
		return 0
	}
}

// tag names the clock of the phase the state is in. A timer that comes back
// with any other tag belongs to a phase already over and is ignored. The room
// already drops stale timers by itself; this is the game's own check, so it
// does not depend on that.
func (s *state) tag() string {
	return fmt.Sprintf("r%d:%s:%d:%t", s.round, s.phase, s.show.next, s.show.rematch)
}

// phaseClock is the full clock for the phase s is in. Creation phases get a
// little more than they show, for the phone's last-second submission to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	switch s.phase {
	case phaseDraw, phaseSlogans, phaseDesign:
		d += s.times.grace
	}
	return game.Timer{After: d, Tag: s.tag()}
}

// waitClock is the clock effect after anything someone hands in, or a
// departure: leave the phase's clock running while anyone still has
// something to do, or cut it short when nobody does. On entering a phase
// (where there is no running clock to keep), "keep" means start the full one.
//
// KeepTimer matters here. The room cancels its clock after any event that
// does not say otherwise, and these are phase-wide deadlines: one must not
// restart every time somebody hands something in, or the last person to do so
// decides how long everyone has.
func waitClock(s *state, done bool) game.Effect {
	if done {
		return game.Timer{After: s.times.settle, Tag: s.tag()}
	}
	return phaseClock(s)
}

// keepOrSettle is waitClock for an event inside a phase that is already
// running its clock.
func keepOrSettle(s *state) game.Effect {
	if s.allDone() {
		return game.Timer{After: s.times.settle, Tag: s.tag()}
	}
	return game.KeepTimer{}
}

// first is ids[0], or "" for an empty list.
func first(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// compareIDs orders card ids like "d2" before "d10": by length, then by text.
// Plain string order would put "d10" first, which is harmless for fairness
// but makes a test's expectations harder to read.
func compareIDs(a, b string) int {
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
