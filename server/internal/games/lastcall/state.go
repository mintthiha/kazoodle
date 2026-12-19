package lastcall

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// phase is where a match is in its lifecycle:
//
//	intro → [question → reveal → (floorIntro → floor → floorReveal) → results] for each round
//	      → escapeIntro → [escape → escapeResults] for each turn → over
//
// The part in round brackets is skipped when nobody is sent to the Killing
// Floor. The floor phase itself has one to three steps; see floor.go.
type phase int

const (
	phaseIntro         phase = iota // the show opens; nobody can act yet
	phaseQuestion                   // everyone answers one trivia question
	phaseReveal                     // the answer, and who it sends down
	phaseFloorIntro                 // which challenge, and its rules
	phaseFloor                      // the challenge is played, a step at a time
	phaseFloorReveal                // who lived and who did not
	phaseResults                    // the leaderboard, after every round
	phaseEscapeIntro                // the corridor, and where everyone starts
	phaseEscape                     // everyone sorts options into a category
	phaseEscapeResults              // who moved, who was caught
	phaseOver                       // the match is over; waiting for the host
)

func (p phase) String() string {
	names := [...]string{
		"intro", "question", "reveal", "floorIntro", "floor", "floorReveal",
		"results", "escapeIntro", "escape", "escapeResults", "over",
	}
	if int(p) < len(names) {
		return names[p]
	}
	return "unknown"
}

// player is one player's record. It is a plain value with no slices or maps
// inside, so copying a map of them copies everything.
type player struct {
	order   int // place in the join order: the last tie-break everywhere
	alive   bool
	money   int
	correct int // trivia questions answered right
	asked   int // trivia questions asked while they were here
}

// state is one match. The room stores it as an opaque game.State; only this
// package reads it. Every handler treats the value it is given as read-only
// and returns a changed clone.
type state struct {
	// ── match-level ──
	roster  []string // every player the match started with, in join order; set once
	present []string // the players still here, in join order; only ever replaced
	opts    options
	times   timings
	locale  string
	seed    uint64

	players map[string]player
	phase   phase

	asked      map[string]bool // question, category and prompt ids used so far
	categories []string        // the categories of the questions asked, in order
	challenges []pb.Challenge  // the challenges played, in order

	// ── the clock ──
	//
	// The room runs the clock; the game only says how long. Pausing needs to
	// know how much is left, so the game also notes when the running clock
	// will run out, from the time each event arrives with.
	now      time.Time     // when the event being handled arrived; zero if unknown
	deadline time.Time     // when the running clock runs out; zero if unknown
	paused   bool          // the host stopped the clock
	left     time.Duration // what was left when it stopped
	resumes  int           // how many times the clock was resumed; part of the tag

	// ── round-level ──
	round    int // from 1; 0 before the first question
	question dealt
	picks    map[string]int // player -> the place of their answer
	safeRuns int            // rounds in a row in which all the living were right
	reason   pb.FloorReason // why atRisk were sent down, or that nobody was
	atRisk   []string       // the living on their way to the Killing Floor
	showdown bool           // the showdown has been played, or is being played
	revived  string         // who was brought back at the end of this round
	floor    *floor         // the challenge being played; nil outside one
	outcome  outcome        // how the latest challenge ended, for its reveal

	// ── the escape ──
	run *race // nil until the escape begins

	// ── the end ──
	winner string
	ending pb.Ending
}

// dealt is a trivia question with its answers shuffled.
type dealt struct {
	id      string
	answers []string
	correct int // the place of the right one
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a slice, map or pointer field is only a small header
// pointing at shared storage, so `c := *s` alone would leave both states
// writing into the same maps. Each map a handler writes into is copied by
// hand, and the two pointers are followed and copied as well.
//
// roster, present, atRisk and question.answers are only ever replaced, never
// written into, so those are shared.
func (s *state) clone() *state {
	c := *s
	c.players = maps.Clone(s.players)
	c.asked = maps.Clone(s.asked)
	// slices.Clone gives a fresh backing array, so appending to the clone's
	// slice cannot write into spare room the original's also points at.
	c.categories = slices.Clone(s.categories)
	c.challenges = slices.Clone(s.challenges)
	c.picks = maps.Clone(s.picks)
	if s.floor != nil {
		c.floor = s.floor.clone()
	}
	if s.run != nil {
		c.run = s.run.clone()
	}
	return &c
}

// at is s as seen at the time an event arrived. It is a shallow copy: only
// now differs, and every handler clones before it writes anything else.
func (s *state) at(now time.Time) *state {
	c := *s
	c.now = now
	return &c
}

// isPresent reports whether id is still in the match.
func (s *state) isPresent(id string) bool {
	return slices.Contains(s.present, id)
}

// living is the players still here who have a body, in join order.
func (s *state) living() []string {
	var out []string
	for _, id := range s.present {
		if s.players[id].alive {
			out = append(out, id)
		}
	}
	return out
}

// pay adds money to a player. A map of structs cannot be changed in place in
// Go (s.players[id].money += n does not compile, because the map hands out a
// copy), so the record is read, changed and put back.
func (s *state) pay(id string, n int) {
	p, ok := s.players[id]
	if !ok {
		return
	}
	p.money += n
	s.players[id] = p
}

// setAlive gives a player a body or takes it away.
func (s *state) setAlive(id string, alive bool) {
	p := s.players[id]
	p.alive = alive
	s.players[id] = p
}

// ahead reports whether a comes before b on the leaderboard: more money, then
// having joined first. It is the last word in every tie, so two players are
// never truly level.
func (s *state) ahead(a, b string) bool {
	x, y := s.players[a], s.players[b]
	if x.money != y.money {
		return x.money > y.money
	}
	return x.order < y.order
}

// richest is the player among ids who is ahead of all the others, or "" if
// there are none.
func (s *state) richest(ids []string) string {
	best := ""
	for _, id := range ids {
		if best == "" || s.ahead(id, best) {
			best = id
		}
	}
	return best
}

// rng is a random source for one decision. It is derived from the match's
// seed and where the match is, plus a purpose number, rather than kept as a
// live generator in the state, so that Advance stays a pure function: the same
// state always shuffles the same way, and a clone cannot disturb the
// original's sequence.
func (s *state) rng(purpose uint64) *rand.Rand {
	turn := 0
	if s.run != nil {
		turn = s.run.turn
	}
	where := uint64(s.round)<<32 | uint64(turn)<<16 | uint64(s.phase)<<8 | purpose
	return rand.New(rand.NewPCG(s.seed, where))
}

// Purposes for rng, so two shuffles never share a stream.
const (
	rngQuestion = iota + 1
	rngAnswers
	rngChallenge
	rngDeal
	rngResolve
	rngLine
	rngCategory
	rngOptions
)

// tag names the clock of the phase the state is in. A timer that comes back
// with any other tag belongs to a phase already over (or to a clock since
// paused) and is ignored, which is what makes a late or doubled expiry
// harmless: no phase can be ended twice.
func (s *state) tag() string {
	step, turn := 0, 0
	if s.floor != nil {
		step = s.floor.step
	}
	if s.run != nil {
		turn = s.run.turn
	}
	return fmt.Sprintf("r%d:t%d:%s:%d:%d", s.round, turn, s.phase, step, s.resumes)
}

// arm is the clock effect for d from now, and notes when it will run out so a
// pause can work out what is left. It writes s.deadline, so it is only called
// on a state the caller owns (a fresh clone).
func (s *state) arm(d time.Duration) game.Timer {
	if s.now.IsZero() {
		s.deadline = time.Time{} // no clock to read: the time left is unknown
	} else {
		s.deadline = s.now.Add(d)
	}
	return game.Timer{After: d, Tag: s.tag()}
}

// remaining is how long is left on the running clock, as of now. When that is
// unknown (the clock was armed by Init or a departure, which arrive with no
// time), it is the phase's whole length: a pause then gives a little back
// rather than taking any away.
func (s *state) remaining() time.Duration {
	if s.deadline.IsZero() || s.now.IsZero() {
		return s.shown()
	}
	return max(s.deadline.Sub(s.now), 0)
}

// without returns a new slice holding ids minus id. It never changes ids,
// which may be shared with another state.
func without(ids []string, id string) []string {
	out := make([]string, 0, len(ids))
	for _, x := range ids {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}
