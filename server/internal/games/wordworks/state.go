package wordworks

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
)

// phase is where a round is in its lifecycle:
//
//	intro → warmup → pool → [answer → vote → results] for each prompt → standings
//
// and after the last round's standings, final. A prompt with fewer than two
// answers has nothing to vote between, so its answer phase goes straight to
// results.
//
// The spec's state names map onto these: its WARMUP_INPUT is warmup,
// WARMUP_REVEAL_OR_PROCESS and WORD_POOL_BUILD are the pool beat,
// ANSWER_INPUT is answer, ANSWER_REVEAL and VOTING are one phase (the vote
// shows the answers), RESULTS is results, ROUND_SCORE is standings, and
// FINAL_RESULTS is final.
type phase int

const (
	phaseIntro     phase = iota // the round is announced; nobody can act yet
	phaseWarmup                 // everyone answers their icebreakers
	phasePool                   // words are cut up and dealt; nobody can act
	phaseAnswer                 // everyone builds an answer to one prompt
	phaseVote                   // everyone votes for an answer
	phaseResults                // who wrote what, and the points
	phaseStandings              // the leaderboard, after a round's last prompt
	phaseFinal                  // the match is over; waiting for the host
)

func (p phase) String() string {
	switch p {
	case phaseIntro:
		return "intro"
	case phaseWarmup:
		return "warmup"
	case phasePool:
		return "pool"
	case phaseAnswer:
		return "answer"
	case phaseVote:
		return "vote"
	case phaseResults:
		return "results"
	case phaseStandings:
		return "standings"
	case phaseFinal:
		return "final"
	default:
		return "unknown"
	}
}

// responseKey is one warm-up answer's place: whose, and which icebreaker. A
// struct can be a map key in Go when every field is comparable, which saves a
// map of maps (and the deep copy a map of maps would need in clone).
type responseKey struct {
	player string
	index  int
}

// state is one match of WordWorks. The room stores it as an opaque
// game.State; only this package reads it. Every handler treats the value it
// is given as read-only and returns a changed clone.
type state struct {
	// ── match-level ──
	roster  []string // every player the match started with, in join order; set once
	present []string // the players still here, in join order; only ever replaced
	opts    options
	times   timings
	locale  string
	seed    uint64

	asked map[string]bool // prompt ids used so far this match
	// ledger is every point paid so far, in order; history is every answer
	// scored so far. Both only ever grow, except that restarting a round
	// takes that round's entries back out.
	ledger     []line
	history    []answer
	restarts   int // restarts so far this match; mixed into rng so a redo deals afresh
	endedEarly bool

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
	round         int // 0-based
	roundRestarts int // how often this round has been restarted
	phase         phase

	warmups   map[string][]string    // player -> their icebreaker prompt ids
	responses map[responseKey]string // each warm-up answer, as cleaned
	prompts   []string               // this round's answer prompt ids, in order
	// tiles is every tile in play this round, by id, and pools is each
	// player's deal. Both are made once, when the words are dealt, and never
	// written into after, so clones share them.
	tiles   map[string]tile
	pools   map[string][]string
	helpers []string          // the helper tile ids, the same for everyone
	spent   map[spentKey]bool // tiles used up, when tiles are consumed
	words   []string          // a sample of the round's words, for the pool beat

	// ── prompt-level ──
	prompt  int                 // 0-based, into prompts
	drafts  map[string][]string // player -> the answer as last saved; values are replaced, never written into
	answers map[string]answer   // author -> their answer to this prompt
	order   []string            // authors, in the order their answers are shown; set as voting opens
	voters  []string            // who may vote, fixed as voting opens
	votes   map[string]string   // voter -> answer letter
	results []answer            // this prompt's answers, scored, in reveal order
	paid    []line              // this prompt's ledger lines
	skipped bool                // this prompt had too few answers to vote on
}

// spentKey is one player's used-up tile.
type spentKey struct {
	player string
	tile   string
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a slice or map field is only a small header pointing
// at shared storage, so `c := *s` alone would leave both states writing into
// the same maps. Each map a handler writes into is copied by hand.
//
// roster, present, prompts, helpers, words, order, voters, results and paid
// are only ever replaced, never written into, and tiles and pools are made
// once a round, so those are shared.
func (s *state) clone() *state {
	c := *s
	c.asked = maps.Clone(s.asked)
	// slices.Clone gives a fresh backing array, so appending to the clone's
	// slice cannot write into spare room the original's also points at.
	c.ledger = slices.Clone(s.ledger)
	c.history = slices.Clone(s.history)
	c.warmups = maps.Clone(s.warmups)
	c.responses = maps.Clone(s.responses)
	c.spent = maps.Clone(s.spent)
	c.drafts = maps.Clone(s.drafts)
	// answer's slices are never written into, so a shallow copy is enough.
	c.answers = maps.Clone(s.answers)
	c.votes = maps.Clone(s.votes)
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

// hasPool reports whether id was dealt into this round: in the match and
// given a pool. Everyone present at the deal was.
func (s *state) hasPool(id string) bool {
	_, ok := s.pools[id]
	return ok
}

// category is what this round's answer prompts are about.
func (s *state) category() string {
	return roundCategories[s.round]
}

// currentPrompt is the id of the prompt being answered or voted on.
func (s *state) currentPrompt() string {
	if s.prompt < len(s.prompts) {
		return s.prompts[s.prompt]
	}
	return ""
}

// answerByLetter finds the answer shown as this letter.
func (s *state) answerByLetter(letter string) (answer, bool) {
	for _, author := range s.order {
		if a := s.answers[author]; a.letter == letter {
			return a, true
		}
	}
	return answer{}, false
}

// tileTexts are the texts of these tiles, in order.
func (s *state) tileTexts(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = s.tiles[id].text
	}
	return out
}

// rng is a random source for one decision. It is derived from the match's
// seed and where the match is (round, restarts, prompt) plus a purpose
// number, rather than kept as a live generator in the state, so that Advance
// stays a pure function: the same state always shuffles the same way, and a
// clone cannot disturb the original's sequence.
func (s *state) rng(purpose uint64) *rand.Rand {
	where := uint64(s.round)<<32 | uint64(s.restarts)<<16 | uint64(s.prompt)<<8 | purpose
	return rand.New(rand.NewPCG(s.seed, where))
}

// Purposes for rng, so two shuffles never share a stream.
const (
	rngWarmups = 1
	rngPrompts = 2
	rngDeal    = 3
	rngSample  = 4
	rngOrder   = 5
)

// tag names the clock of the phase the state is in. A timer that comes back
// with any other tag belongs to a phase already over (or to a clock since
// paused) and is ignored.
func (s *state) tag() string {
	return fmt.Sprintf("r%d.%d:p%d:%s:%d", s.round, s.restarts, s.prompt, s.phase, s.resumes)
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
