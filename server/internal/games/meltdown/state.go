package meltdown

import (
	"maps"
	"math/rand/v2"
	"slices"
)

// phase is where a round is in its lifecycle:
//
//	text round:    intro → answer → shuffle → twist → vote → results → standings
//	picture round: intro → pick   → shuffle → twist → vote → results → standings
//
// and after the last round's standings, final. A round with fewer than two
// posts has nothing to vote between, so twist goes straight to results.
//
// The spec's state names map onto these: its GAME_START and NEXT_ROUND are an
// intro, ANSWER_DISTRIBUTION and IMAGE_DISTRIBUTION are the shuffle,
// MANIPULATION and CAPTION_CREATION are the twist, and FINISHED is final.
type phase int

const (
	phaseIntro     phase = iota // the round is announced; nobody can act yet
	phaseAnswer                 // everyone answers their own question
	phasePick                   // picture round: everyone picks a picture
	phaseShuffle                // answers are handed out; nobody can act
	phaseTwist                  // everyone puts the answer they got in context
	phaseVote                   // everyone votes for a post
	phaseResults                // who said it, who twisted it, the points
	phaseStandings              // the leaderboard
	phaseFinal                  // the match is over; waiting for the host
)

func (p phase) String() string {
	switch p {
	case phaseIntro:
		return "intro"
	case phaseAnswer:
		return "answer"
	case phasePick:
		return "pick"
	case phaseShuffle:
		return "shuffle"
	case phaseTwist:
		return "twist"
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

// entry is one player's contribution as it travels through a round: their
// answer (or the picture they picked), who it was handed to, and what that
// person made of it. Every field is a plain value, so copying an entry copies
// all of it.
type entry struct {
	round    int    // 0-based
	author   string // answered the question, or picked the picture
	question string // the question's id; "" in the picture round
	answer   string // the words as typed, or a fallback
	auto     bool   // the author never answered; answer is a fallback
	picture  string // the picture's id, in the picture round

	twister  string // who it was handed to; "" until the shuffle
	scenario string // what they were asked to make of it
	twist    string // what they made; "" until they send it

	post  string // the post's letter once voting opens; "" if it never became one
	votes int

	authorPoints, twisterPoints int
	best                        bool // the round's Best Burn
}

// isPost reports whether this entry was made into a post: someone twisted it
// in time.
func (e entry) isPost() bool { return e.twist != "" }

// state is one match of Internet Meltdown. The room stores it as an opaque
// game.State; only this package reads it. Every handler treats the value it is
// given as read-only and returns a changed clone.
type state struct {
	// ── match-level ──
	roster  []string // every player the match started with, in join order; set once
	present []string // the players still here, in join order; only ever replaced
	opts    options
	times   timings
	locale  string
	seed    uint64

	askedQuestions map[string]bool // question ids asked so far this match
	pairs          map[string]int  // "author>twister" -> how often it has happened
	seenScenarios  map[string]bool // "player|scenario" for every task handed out
	// ledger is each finished round's points, by player. A round's map is
	// made once, when its results are scored, and never written to again, so
	// clones can share it.
	ledger     []map[string]int
	history    []entry // every entry of every finished round, in order
	endedEarly bool    // the match stopped before its end

	// ── round-level ──
	round int // 0-based
	phase phase

	questions map[string]string   // player -> the question id they were asked
	offers    map[string][]string // player -> the picture ids they were offered; never changed after
	entries   map[string]entry    // author -> their entry this round
	order     []string            // authors of this round's posts, in the order shown; set as voting opens
	voters    []string            // who may vote, fixed as voting opens
	votes     map[string]string   // voter -> post letter
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a slice or map field is only a small header pointing
// at shared storage, so `c := *s` alone would leave both states writing into
// the same maps. Each one a handler writes into is copied by hand.
//
// roster, present, offers, order and voters are never written into after they
// are made (they are only ever replaced), and the ledger's maps are never
// written into after they are added, so those are shared.
func (s *state) clone() *state {
	c := *s
	c.askedQuestions = maps.Clone(s.askedQuestions)
	c.pairs = maps.Clone(s.pairs)
	c.seenScenarios = maps.Clone(s.seenScenarios)
	// slices.Clone gives a fresh backing array, so appending to the clone's
	// slice cannot write into spare room the original's also points at.
	c.ledger = slices.Clone(s.ledger)
	c.history = slices.Clone(s.history)
	c.questions = maps.Clone(s.questions)
	// entry holds only plain values, so a shallow map copy copies them all.
	c.entries = maps.Clone(s.entries)
	c.votes = maps.Clone(s.votes)
	return &c
}

// isPicture reports whether the round being played is the picture round.
func (s *state) isPicture() bool {
	return s.opts.pictureRound && s.round == s.opts.rounds-1
}

// isLast reports whether the round being played is the match's last, whose
// points count double.
func (s *state) isLast() bool {
	return s.round == s.opts.rounds-1
}

// multiplier is what this round's points are multiplied by.
func (s *state) multiplier() int {
	if s.isLast() {
		return lastRoundMultiplier
	}
	return 1
}

// isPresent reports whether id is still in the match.
func (s *state) isPresent(id string) bool {
	return slices.Contains(s.present, id)
}

// taskOf finds the entry a player was handed to twist this round.
func (s *state) taskOf(twister string) (entry, bool) {
	for _, e := range s.entries {
		if e.twister == twister {
			return e, true
		}
	}
	return entry{}, false
}

// postByLetter finds the entry shown as this post.
func (s *state) postByLetter(letter string) (entry, bool) {
	for _, author := range s.order {
		if e := s.entries[author]; e.post == letter {
			return e, true
		}
	}
	return entry{}, false
}

// rng is a random source for one decision in the current round. It is derived
// from the match's seed, the round and a purpose number, rather than kept as a
// live generator in the state, so that Advance stays a pure function: the same
// state always shuffles the same way, and a clone cannot disturb the
// original's sequence.
func (s *state) rng(purpose uint64) *rand.Rand {
	return rand.New(rand.NewPCG(s.seed, uint64(s.round)<<8|purpose))
}

// Purposes for rng, so two shuffles in one round never share a stream.
const (
	rngQuestions = 1
	rngFallback  = 2
	rngDeal      = 3
	rngScenarios = 4
	rngPosts     = 5
	rngPictures  = 6
	rngAutoPick  = 7
)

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
