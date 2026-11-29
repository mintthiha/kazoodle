package encore

import (
	"fmt"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// This file is the season's state machine: what ending each phase leads to,
// and what entering each phase tells the room. Every way of moving on — a
// clock running out, everyone being done, the host pressing Next — comes
// through endPhase, and every phase is announced by enter, so no path can
// move the season on and forget to say so.

// endPhase moves the season on from wherever it is, as if the phase's clock
// had run out. It returns the new state and everything the room must be told.
func endPhase(st *state) (*state, []game.Effect) {
	if st.phase == phaseFinal {
		return st, nil // only Finish leaves the final screen
	}

	next := st.clone()
	switch st.phase {
	case phaseCasting:
		next.closeCasting()

	case phaseCast:
		next.startRound(0)

	case phaseIntro:
		next.phase = phaseWrite

	case phaseWrite:
		next.closeWriting()

	case phaseAnswers:
		if next.voteSkipped {
			next.closeVote()
		} else {
			next.phase = phaseVote
		}

	case phaseVote:
		next.closeVote()

	case phaseResult:
		if needsTarget(next.advantage()) && len(next.holders) > 0 {
			next.phase = phaseAdvantage
		} else {
			next.openElimination()
		}

	case phaseAdvantage:
		next.openElimination()

	case phaseElimVote:
		next.closeElimVote()

	case phaseElimResult:
		if next.isPresent(next.eliminated) {
			next.phase = phaseGoodbye
		} else {
			next.afterRound()
		}

	case phaseGoodbye:
		if next.isPresent(next.eliminated) {
			next.cast[next.eliminated] = next.after
			next.phase = phaseReentry
		} else {
			next.afterRound()
		}

	case phaseReentry:
		next.afterRound()

	case phaseFinaleVote:
		next.closeFinaleVote()
	}
	return next, enter(next)
}

// advantage is the current round's advantage.
func (s *state) advantage() pb.Advantage {
	return s.advantages[s.round]
}

// closeCasting turns every profile into a contestant. A player who picked
// nothing in time is cast with a detail from the list and a look at random:
// casting must never hold the season up.
func (s *state) closeCasting() {
	r := s.rng(rngDefaults)
	for _, id := range s.present {
		p, ok := s.profiles[id]
		if !ok {
			p = profile{
				tag:    s.tagOffers[r.IntN(len(s.tagOffers))],
				lookID: content.Looks[r.IntN(len(content.Looks))].ID,
			}
		}
		s.cast[id] = contestant{name: s.names[id], tag: p.tag, lookID: p.lookID, version: 1}
	}
	s.phase = phaseCast
}

// startRound resets every round-level field and deals round i's prompt (and
// in the connections round, its pairs).
func (s *state) startRound(i int) {
	s.round = i
	s.phase = phaseIntro
	s.players = s.present

	ch := season[i]
	s.skips = 0
	s.promptsUsed = nil
	s.drawPrompt()
	s.pairs, s.pairOrder = nil, nil
	if ch.kind == pb.RoundKind_ROUND_KIND_CONNECTIONS {
		s.pairs, s.pairOrder = pairUp(s.players, s.rng(rngPairs))
	}

	s.drafts = make(map[string]string)
	s.targets = make(map[string]string)
	s.answers = nil
	s.voters = nil
	s.votes = make(map[string]string)
	s.voteSkipped = false
	s.answerVotes = nil
	s.winners = nil
	s.winnerDrawn = false
	s.bonus = nil
	s.holders = make(map[string]string)
	s.plays = nil
	s.candidates, s.protected, s.blocked, s.elimVoters = nil, nil, nil, nil
	s.adjust, s.weights = nil, nil
	s.runoff = false
	s.elimVotes = make(map[string]string)
	s.firstVotes, s.firstTally, s.runoffTally = nil, nil, nil
	s.eliminated, s.drawn = "", false
	s.goodbye, s.goodbyeSent = "", false
	s.before, s.after = contestant{}, contestant{}
}

// drawPrompt deals the round a prompt it has not shown yet, and reports
// whether there was one left. Each round kind has its own list, so no prompt
// can come up twice in a season.
func (s *state) drawPrompt() bool {
	prompts := content.Prompts[season[s.round].key]
	var fresh []int
	for i := range prompts {
		if !slices.Contains(s.promptsUsed, i) {
			fresh = append(fresh, i)
		}
	}
	if len(fresh) == 0 {
		return false
	}
	i := fresh[s.rng(rngPrompt).IntN(len(fresh))]
	// Concat makes a new slice: promptsUsed may be shared with an older state.
	s.promptsUsed = slices.Concat(s.promptsUsed, []int{i})
	s.prompt = prompts[i].in(s.locale)
	return true
}

// closeWriting turns the drafts into the answers to show, in display order:
// pairs side by side in the connections round, shuffled in the anonymous
// round so the order gives nobody away, join order otherwise. A player who
// wrote nothing still has an answer, with no words, so the screen can say
// "no answer" — unless they have also left, when there is nothing to say.
func (s *state) closeWriting() {
	order := s.players
	switch season[s.round].kind {
	case pb.RoundKind_ROUND_KIND_CONNECTIONS:
		order = s.pairOrder
	case pb.RoundKind_ROUND_KIND_ANONYMOUS:
		order = slices.Clone(s.players)
		r := s.rng(rngShuffle)
		r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	}

	s.answers = nil
	for _, id := range order {
		text := s.drafts[id]
		if text == "" && !s.isPresent(id) {
			continue
		}
		s.answers = append(s.answers, answer{
			id:     fmt.Sprintf("a%d", len(s.answers)+1),
			author: id,
			text:   text,
			target: s.targets[id], // "" outside the accusation round
		})
	}

	// Only someone with an answer to choose is asked to vote. A vote needs
	// two answers with words, or there is no choice for anyone.
	s.voters = nil
	for _, id := range s.present {
		if len(votableFor(s.answers, id)) > 0 {
			s.voters = append(s.voters, id)
		}
	}
	s.voteSkipped = written(s.answers) < 2
	s.phase = phaseAnswers
}

// closeVote counts the challenge vote, pays a point per vote, pays the
// winner's bonus to every author of a top answer, and hands the round's
// advantage to one of them. The bonus is shared on a tie, as the spec asks;
// the advantage is not: a tie for it is drawn by the show, the same way a
// deadlocked elimination is.
//
// Sharing the advantage among the tied was tried first and broke the game: a
// small table often spreads its votes one each, and five-way Immunity
// protects nobody while five Point Swaps cancel each other out. One
// advantage per round keeps every one of them meaningful.
//
// With the vote skipped, a lone answer wins by default and no answer means
// no winner.
func (s *state) closeVote() {
	s.answerVotes = tally(s.votes)
	for _, a := range s.answers {
		if n := s.answerVotes[a.id]; n > 0 {
			s.addScore(a.author, n*scoring.perVote, pb.ScoreReason_SCORE_REASON_CHALLENGE)
		}
	}

	switch {
	case !s.voteSkipped:
		s.winners = topAuthors(s.answers, s.answerVotes)
		s.bonus = s.winners
		for _, id := range s.bonus {
			s.addScore(id, scoring.winnerBonus, pb.ScoreReason_SCORE_REASON_WINNER)
		}
		if len(s.winners) > 1 {
			// Draw among the tied who are still here, so the advantage has
			// someone to hold it; among all of them if none are.
			pool := intersect(s.winners, s.present)
			if len(pool) == 0 {
				pool = s.winners
			}
			s.winners = []string{pool[s.rng(rngWinner).IntN(len(pool))]}
			s.winnerDrawn = true
		}
	case written(s.answers) == 1:
		for _, a := range s.answers {
			if a.text != "" {
				s.winners = []string{a.author}
			}
		}
	default:
		s.winners = nil
	}

	s.holders = make(map[string]string)
	for _, id := range s.winners {
		if s.isPresent(id) {
			s.holders[id] = ""
		}
	}
	s.phase = phaseResult
}

// openElimination plays the round's advantages and opens the vote. Bonus
// Points and Point Swap change scores now, before anyone is voted out;
// protection, blocks and cancels shape the vote itself.
func (s *state) openElimination() {
	adv := s.advantage()
	s.plays = playsOf(adv, s.holders, s.players)
	for _, p := range s.plays {
		if !s.isPresent(p.target) || !s.isPresent(p.holder) {
			continue
		}
		switch adv {
		case pb.Advantage_ADVANTAGE_BONUS:
			s.addScore(p.target, scoring.advantageBonus, pb.ScoreReason_SCORE_REASON_BONUS)
		case pb.Advantage_ADVANTAGE_POINT_SWAP:
			s.swapScores(p.holder, p.target)
		}
	}

	protected, blocked, adjust, weights := shields(adv, s.plays)
	s.candidates = s.present
	s.protected = intersect(protected, s.present)
	if len(s.protected) == len(s.candidates) {
		// Everyone is protected: nobody is. See eligibleOf.
		s.protected = nil
	}
	s.blocked = intersect(blocked, s.present)
	s.adjust, s.weights = adjust, weights
	s.elimVoters = nil
	for _, id := range s.present {
		if !slices.Contains(s.blocked, id) {
			s.elimVoters = append(s.elimVoters, id)
		}
	}
	s.runoff = false
	s.elimVotes = make(map[string]string)
	s.phase = phaseElimVote
}

// closeElimVote counts an elimination vote. One leader is voted out. A
// shared lead gets one runoff between the tied; a runoff that ties again, or
// a vote nobody cast a counting vote in, is drawn by the show, so a round can
// never stall.
func (s *state) closeElimVote() {
	eligible := eligibleOf(s.candidates, s.protected, s.present)
	var counts map[string]int
	if !s.runoff {
		s.firstVotes = s.elimVotes
		s.firstTally = weightedTally(s.elimVotes, s.weights)
		counts = countedVotes(s.elimVotes, eligible, s.adjust, s.weights)
	} else {
		// A cancel or a nomination is spent on the first vote; a double vote
		// counts in the runoff too.
		s.runoffTally = weightedTally(s.elimVotes, s.weights)
		counts = countedVotes(s.elimVotes, eligible, nil, s.weights)
	}
	top := leaders(counts, eligible)

	switch {
	case len(top) == 1:
		s.eliminate(top[0], false)
	case len(top) > 1 && !s.runoff:
		s.runoff = true
		s.candidates = top
		s.elimVoters = intersect(s.elimVoters, s.present)
		s.elimVotes = make(map[string]string)
		// Still phaseElimVote: the runoff is the same phase, run again.
	case len(top) > 1:
		s.eliminate(top[s.rng(rngDraw).IntN(len(top))], true)
	default:
		s.eliminate(eligible[s.rng(rngDraw).IntN(len(eligible))], true)
	}
}

// eliminate votes id out: a point to everyone who voted for them, in either
// vote, the penalty to them, and their next identity chosen. They keep
// everything else — this is a recast, not an exit.
func (s *state) eliminate(id string, drawn bool) {
	s.eliminated = id
	s.drawn = drawn
	for _, voter := range s.players {
		if s.firstVotes[voter] == id || (s.runoff && s.elimVotes[voter] == id) {
			s.addScore(voter, scoring.correctVote, pb.ScoreReason_SCORE_REASON_CORRECT_VOTE)
		}
	}
	s.addScore(id, -scoring.recastPenalty, pb.ScoreReason_SCORE_REASON_RECAST)
	s.recasts[id]++
	s.before = s.cast[id]
	s.after = recastOf(s.before, s.names[id], s.takenNames(id), s.locale, s.rng(rngRecast))
	s.phase = phaseElimResult
}

// takenNames is every name a recast of id must not take: each other
// contestant's stage name, the names they went by before, and every
// player's joined name, departed players included. Two cards on screen never
// read the same, and "formerly Ena" only ever means one person.
func (s *state) takenNames(id string) []string {
	var out []string
	for _, other := range s.roster {
		out = append(out, s.names[other])
		if c, ok := s.cast[other]; ok && other != id {
			out = append(out, c.name)
			out = append(out, c.previous...)
		}
	}
	return out
}

// afterRound starts the next round, or opens the finale vote after the last.
func (s *state) afterRound() {
	if s.round+1 < len(season) {
		s.startRound(s.round + 1)
		return
	}
	s.finaleVotes = make(map[string]string)
	s.phase = phaseFinaleVote
}

// closeFinaleVote pays every contestant for the finale votes they got and
// goes to the final scores.
func (s *state) closeFinaleVote() {
	s.finaleTally = tally(s.finaleVotes)
	for _, id := range s.roster {
		if n := s.finaleTally[id]; n > 0 {
			s.addScore(id, n*scoring.finaleVote, pb.ScoreReason_SCORE_REASON_FINALE_VOTE)
		}
	}
	s.phase = phaseFinal
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, who it waits on, any private messages that
// come with it, the phase's clock, and every score change the step made.
func enter(s *state) []game.Effect {
	var out []game.Effect
	switch s.phase {
	case phaseCasting:
		out = []game.Effect{game.Send{Msg: castingPhase(s)}, game.Send{Msg: progress(s)}}
	case phaseCast:
		out = []game.Effect{game.Send{Msg: castReveal(s)}}
	case phaseIntro:
		out = []game.Effect{game.Send{Msg: roundIntro(s)}}
	case phaseWrite:
		out = []game.Effect{game.Send{Msg: writePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseAnswers:
		out = []game.Effect{game.Send{Msg: answersPhase(s)}}
		for _, a := range s.answers {
			out = append(out, game.Send{To: []string{a.author}, Msg: yourEntry(a.id)})
		}
	case phaseVote:
		out = []game.Effect{game.Send{Msg: votePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseResult:
		out = []game.Effect{game.Send{Msg: challengeResult(s)}}
		for _, id := range s.holderOrder() {
			out = append(out, game.Send{To: []string{id}, Msg: yourAdvantage(s, id)})
		}
	case phaseAdvantage:
		out = []game.Effect{game.Send{Msg: advantagePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseElimVote:
		out = []game.Effect{game.Send{Msg: elimVotePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseElimResult:
		out = []game.Effect{game.Send{Msg: elimResult(s)}}
	case phaseGoodbye:
		out = []game.Effect{game.Send{Msg: goodbyePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseReentry:
		out = []game.Effect{game.Send{Msg: reentry(s)}}
	case phaseFinaleVote:
		out = []game.Effect{game.Send{Msg: finaleVotePhase(s)}, game.Send{Msg: progress(s)}}
	case phaseFinal:
		// No clock: the final screen stays up until the host sends Finish.
		return append([]game.Effect{game.Send{Msg: finalResult(s)}}, scoreSends(s)...)
	}
	out = append(out, phaseClock(s))
	return append(out, scoreSends(s)...)
}

// scoreSends tells each player privately about every change to their own
// score in this step. Nobody is ever told anyone else's.
func scoreSends(s *state) []game.Effect {
	out := make([]game.Effect, 0, len(s.news))
	for _, n := range s.news {
		out = append(out, game.Send{To: []string{n.player}, Msg: yourScore(n)})
	}
	return out
}

// holderOrder is this round's advantage holders, in join order.
func (s *state) holderOrder() []string {
	var out []string
	for _, id := range s.players {
		if _, ok := s.holders[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// waitedOn is who the current phase is waiting for, in join order. Phases
// that only show something wait on nobody and return nil.
func (s *state) waitedOn() []string {
	switch s.phase {
	case phaseCasting:
		return s.present
	case phaseWrite:
		return intersect(s.players, s.present)
	case phaseVote:
		return intersect(s.voters, s.present)
	case phaseAdvantage:
		return intersect(s.holderOrder(), s.present)
	case phaseElimVote:
		return intersect(s.elimVoters, s.present)
	case phaseGoodbye:
		return intersect([]string{s.eliminated}, s.present)
	case phaseFinaleVote:
		return s.present
	default:
		return nil
	}
}

// doneWith reports whether a player has nothing left to do in this phase.
func (s *state) doneWith(id string) bool {
	switch s.phase {
	case phaseCasting:
		_, ok := s.profiles[id]
		return ok
	case phaseWrite:
		return s.drafts[id] != ""
	case phaseVote:
		_, ok := s.votes[id]
		return ok
	case phaseAdvantage:
		return s.holders[id] != ""
	case phaseElimVote:
		_, ok := s.elimVotes[id]
		return ok
	case phaseGoodbye:
		return s.goodbyeSent
	case phaseFinaleVote:
		_, ok := s.finaleVotes[id]
		return ok
	default:
		return true
	}
}

// allDone reports whether the phase waits on players and none of them has
// anything left to do, so it can end early.
func (s *state) allDone() bool {
	switch s.phase {
	case phaseCasting, phaseWrite, phaseVote, phaseAdvantage, phaseElimVote, phaseGoodbye, phaseFinaleVote:
		for _, id := range s.waitedOn() {
			if !s.doneWith(id) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// shown is how long the phase s is in lasts, as players are told it.
func (s *state) shown() time.Duration {
	if s.times.override > 0 {
		return s.times.override
	}
	t := s.times
	switch s.phase {
	case phaseCasting:
		return t.casting
	case phaseCast:
		return t.cast + t.castEach*time.Duration(len(s.present))
	case phaseIntro:
		return t.intro
	case phaseWrite:
		return season[s.round].write * time.Duration(s.opts.pace) / 100
	case phaseAnswers:
		return t.answers + t.answersEach*time.Duration(len(s.answers))
	case phaseVote:
		return t.vote
	case phaseResult:
		return t.result
	case phaseAdvantage:
		return t.advantage
	case phaseElimVote:
		if s.runoff {
			return t.runoff
		}
		return t.elimVote
	case phaseElimResult:
		return t.elimResult
	case phaseGoodbye:
		return t.goodbye
	case phaseReentry:
		return t.reentry
	case phaseFinaleVote:
		return t.finaleVote
	default:
		return 0
	}
}

// tag names the clock of the phase the state is in. A runoff is the
// elimination vote run a second time, and a swapped prompt reruns the intro,
// so whether this is the runoff and how many swaps there have been are part
// of the name. A timer that comes back with any other tag belongs to a phase
// already over and is ignored.
func (s *state) tag() string {
	return fmt.Sprintf("r%d.%d:%s:%t", s.round, s.skips, s.phase, s.runoff)
}

// phaseClock is the full clock for the phase s is in. Phases a player taps
// or types against get a little more than they show, for a last-second
// message to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	switch s.phase {
	case phaseCasting, phaseWrite, phaseVote, phaseAdvantage, phaseElimVote, phaseGoodbye, phaseFinaleVote:
		d += s.times.grace
	}
	return game.Timer{After: d, Tag: s.tag()}
}

// keepOrSettle is the clock effect after anything someone hands in, or a
// departure: leave the phase's clock running while anyone still has
// something to do, or cut it short when nobody does.
//
// KeepTimer matters here. The room cancels its clock after any event that
// does not say otherwise, and these are phase-wide deadlines: one must not
// restart every time somebody hands something in, or the last person to do
// so decides how long everyone has.
func keepOrSettle(s *state) game.Effect {
	if s.allDone() {
		return game.Timer{After: s.times.settle, Tag: s.tag()}
	}
	return game.KeepTimer{}
}
