package friendprint

import (
	"fmt"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// This file is the match's state machine: what ending each phase leads to, and
// what entering each phase tells the room. Every way of moving the match on —
// a clock running out, everyone being done, the host pressing Next — comes
// through endPhase, and every phase is announced by enter, so no path can move
// the match on and forget to say so.

// startRound returns the state for round i: match-level fields carried over
// from s, round-level fields fresh, and the themes for its vote chosen. The
// new state shares s's match-level maps, so it must only be used in place of
// s (as endPhase does with a clone it owns), never alongside it.
func (s *state) startRound(i int) *state {
	next := &state{
		roster:     s.roster,
		present:    s.present,
		opts:       s.opts,
		times:      s.times,
		locale:     s.locale,
		seed:       s.seed,
		usedThemes: s.usedThemes,
		banked:     s.banked,
		earned:     s.earned,

		round:      i,
		phase:      phaseTheme,
		cast:       s.present,
		themeVotes: make(map[string]string),
		ballots:    make(map[string]map[string]string),
		locked:     make(map[string]bool),
		points:     make(map[string]int),
	}
	next.offers = offerThemes(content.Themes, next.usedThemes, themesOffered, next.rng(rngOffers))
	return next
}

// endPhase moves the match on from wherever it is, as if the phase's clock had
// run out. It returns the new state and everything the room must be told.
func endPhase(st *state) (*state, []game.Effect) {
	if st.phase == phaseFinal {
		return st, nil // only Finish leaves the final screen
	}

	next := st.clone()
	switch st.phase {
	case phaseTheme:
		next.chooseTheme()

	case phaseRoles:
		next.phase = phaseAssign

	case phaseAssign:
		next.closeBallots()
		next.openReveal(0)

	case phaseReveal:
		if r := next.results[next.cursor]; r.isTie() {
			next.openTieBreak(r.leaders, false)
		} else {
			next.nextRole()
		}

	case phaseDefence:
		next.openTieVote()

	case phaseTieVote:
		next.settleTie()

	case phaseVerdict:
		next.nextRole()

	case phaseRecap:
		next.phase = phaseStandings

	case phaseStandings:
		if next.round+1 < next.opts.rounds {
			next.bank()
			next = next.startRound(next.round + 1)
		} else {
			next.phase = phaseFinal
		}
	}
	return next, enter(next)
}

// bank moves the round's points into the match's total.
func (s *state) bank() {
	for id, pts := range s.points {
		s.banked[id] += pts
	}
	s.points = make(map[string]int)
}

// chooseTheme counts the theme vote and deals the winning theme's roles, one
// per player. A tie, or a vote nobody cast, is settled by drawing among the
// leaders.
func (s *state) chooseTheme() {
	counts := tallyVotes(s.themeVotes)
	s.themeCounts = make([]int, len(s.offers))
	for i, id := range s.offers {
		s.themeCounts[i] = counts[id]
	}

	leaders := leadersOf(counts, s.offers)
	if len(leaders) == 0 {
		leaders = s.offers // nobody voted: every theme is as good as another
	}
	s.theme = leaders[0]
	if len(leaders) > 1 {
		s.theme = leaders[s.rng(rngThemeDraw).IntN(len(leaders))]
		s.themeDrawn = true
	}
	s.usedThemes[s.theme] = true

	th, _ := themeByID(s.theme) // every offer came from the catalogue
	s.roles = pickRoles(th, len(s.cast), s.rng(rngRoles))
	s.phase = phaseRoles
}

// closeBallots ends the matching and counts every role.
//
// A ballot counts as it stands, locked or not: whatever a player had saved
// when the clock ran out is their ballot, even if it is only half filled in.
// Their phone has been telling them so. The one exception is a player who
// left the room without locking: an abandoned draft is nobody's opinion.
func (s *state) closeBallots() {
	for voter := range s.ballots {
		if !s.locked[voter] && !s.isPresent(voter) {
			delete(s.ballots, voter)
		}
	}
	s.results = make([]result, len(s.roles))
	for i, roleID := range s.roles {
		counts := tallyRole(roleID, s.ballots)
		s.results[i] = result{role: roleID, counts: counts, leaders: leadersOf(counts, s.cast)}
	}
}

// openReveal shows role i's count. A single leader takes the role there and
// then; a shared lead waits for its tie-break; no votes at all leaves the
// role with nobody.
func (s *state) openReveal(i int) {
	s.cursor = i
	s.tie = tieBreak{}
	if r := s.results[i]; len(r.leaders) == 1 {
		s.settle(r.leaders[0], pb.TieOutcome_TIE_OUTCOME_UNSPECIFIED, nil)
	}
	s.phase = phaseReveal
}

// nextRole moves the reveal on to the next role, or to the recap after the
// last.
func (s *state) nextRole() {
	if s.cursor+1 < len(s.results) {
		s.openReveal(s.cursor + 1)
		return
	}
	s.tie = tieBreak{}
	s.phase = phaseRecap
}

// settle gives the role being revealed to winner and pays out: a point to
// everyone whose ballot said so, and the bonus to the winner if they won a
// tie-break vote. It runs exactly once per role, which is what makes "points
// are awarded exactly once" true.
func (s *state) settle(winner string, outcome pb.TieOutcome, tieCounts map[string]int) {
	r := s.results[s.cursor]
	r.winner = winner
	r.outcome = outcome
	r.tieCounts = tieCounts
	r.scorers = scorersOf(r.role, winner, s.ballots, s.cast)
	for _, voter := range r.scorers {
		s.points[voter] += pointsPerMatch
	}
	if outcome == pb.TieOutcome_TIE_OUTCOME_VOTE {
		r.bonus = tieBreakBonus
		s.points[winner] += r.bonus
	}
	s.results[s.cursor] = r
	s.earned = append(s.earned, earnedRole{round: s.round, player: winner, theme: s.theme, role: r.role})
}

// openTieBreak starts a tie-break between tied, or its sudden-death rerun.
// Only players still in the room can defend themselves. If that leaves one,
// the role is theirs by default; if it leaves none, it is drawn among the
// tied. Neither earns the bonus: nobody won anything.
func (s *state) openTieBreak(tied []string, sudden bool) {
	r := s.results[s.cursor]
	r.tieBreak = true
	s.results[s.cursor] = r

	here := intersect(tied, s.present)
	switch len(here) {
	case 0:
		s.settle(tied[s.rng(rngChance).IntN(len(tied))], pb.TieOutcome_TIE_OUTCOME_CHANCE, nil)
		s.phase = phaseVerdict
	case 1:
		s.settle(here[0], pb.TieOutcome_TIE_OUTCOME_DEFAULT, nil)
		s.phase = phaseVerdict
	default:
		s.tie = tieBreak{candidates: here, sudden: sudden, words: make(map[string]string)}
		s.phase = phaseDefence
	}
}

// openTieVote closes the defences and lets the others vote.
func (s *state) openTieVote() {
	s.tie.voters = tieVoters(s.tie.candidates, s.present)
	s.tie.votes = make(map[string]string)
	s.phase = phaseTieVote
}

// settleTie counts the tie-break vote. One leader wins the role and the
// bonus. A tie here gets one sudden-death rerun between those still tied;
// if that ties as well, the role is drawn, so a round can never stall.
func (s *state) settleTie() {
	counts := tallyVotes(s.tie.votes)
	leaders := leadersOf(counts, s.tie.candidates)
	if len(leaders) == 0 {
		leaders = s.tie.candidates // nobody voted: still tied, all of them
	}

	switch {
	case len(leaders) == 1:
		s.settle(leaders[0], pb.TieOutcome_TIE_OUTCOME_VOTE, counts)
		s.phase = phaseVerdict
	case !s.tie.sudden:
		s.openTieBreak(leaders, true)
	default:
		s.settle(leaders[s.rng(rngChance).IntN(len(leaders))], pb.TieOutcome_TIE_OUTCOME_CHANCE, counts)
		s.phase = phaseVerdict
	}
}

// enter is everything the room must be told as a phase begins: the broadcast
// that says which phase this is, who it is waiting on, and the phase's clock.
func enter(s *state) []game.Effect {
	switch s.phase {
	case phaseTheme:
		return []game.Effect{game.Send{Msg: themeVotePhase(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}
	case phaseRoles:
		return []game.Effect{game.Send{Msg: rolesPhase(s)}, phaseClock(s)}
	case phaseAssign:
		return []game.Effect{game.Send{Msg: assignPhase(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}
	case phaseReveal:
		return []game.Effect{game.Send{Msg: roleReveal(s)}, phaseClock(s)}
	case phaseDefence:
		return []game.Effect{game.Send{Msg: defencePhase(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}
	case phaseTieVote:
		return []game.Effect{game.Send{Msg: tieVotePhase(s)}, game.Send{Msg: progress(s)}, phaseClock(s)}
	case phaseVerdict:
		return []game.Effect{game.Send{Msg: tieResult(s)}, phaseClock(s)}
	case phaseRecap:
		return []game.Effect{game.Send{Msg: roundRecap(s)}, phaseClock(s)}
	case phaseStandings:
		return []game.Effect{game.Send{Msg: leaderboard(s)}, phaseClock(s)}
	case phaseFinal:
		// No clock: the final screen stays up until the host sends Finish.
		return []game.Effect{game.Send{Msg: finalResult(s)}}
	default:
		return nil
	}
}

// waitedOn is who the current phase is waiting for, in join order. Phases
// that only show something wait on nobody and return nil.
func (s *state) waitedOn() []string {
	switch s.phase {
	case phaseTheme, phaseAssign:
		return s.present
	case phaseDefence:
		return intersect(s.tie.candidates, s.present)
	case phaseTieVote:
		return intersect(s.tie.voters, s.present)
	default:
		return nil
	}
}

// doneWith reports whether a player has nothing left to do in this phase.
func (s *state) doneWith(id string) bool {
	switch s.phase {
	case phaseTheme:
		_, voted := s.themeVotes[id]
		return voted
	case phaseAssign:
		return s.locked[id]
	case phaseDefence:
		_, wrote := s.tie.words[id]
		return wrote
	case phaseTieVote:
		_, voted := s.tie.votes[id]
		return voted
	default:
		return true
	}
}

// allDone reports whether the phase is one that waits on players and none of
// them has anything left to do, so it can end early.
func (s *state) allDone() bool {
	switch s.phase {
	case phaseTheme, phaseAssign, phaseDefence, phaseTieVote:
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
	roles := time.Duration(len(s.roles))
	switch s.phase {
	case phaseTheme:
		return t.themeVote
	case phaseRoles:
		return t.roles + t.rolesEach*roles
	case phaseAssign:
		return t.assignBase + s.opts.perRole*roles
	case phaseReveal:
		return t.reveal
	case phaseDefence:
		return t.defence
	case phaseTieVote:
		return t.tieVote
	case phaseVerdict:
		return t.verdict
	case phaseRecap:
		return t.recap + t.recapEach*roles
	case phaseStandings:
		return t.standings
	default:
		return 0
	}
}

// tag names the clock of the phase the state is in. A reveal happens once per
// role and a tie-break can run twice, so the role and the sudden-death flag
// are part of the name. A timer that comes back with any other tag belongs to
// a phase already over and is ignored.
func (s *state) tag() string {
	return fmt.Sprintf("r%d:%s:%d:%t", s.round, s.phase, s.cursor, s.tie.sudden)
}

// phaseClock is the full clock for the phase s is in. Phases a player taps or
// types against get a little more than they show, for a last-second message
// to land.
func phaseClock(s *state) game.Timer {
	d := s.shown()
	switch s.phase {
	case phaseAssign, phaseDefence:
		d += s.times.grace
	}
	return game.Timer{After: d, Tag: s.tag()}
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
