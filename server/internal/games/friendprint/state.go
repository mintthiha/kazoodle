package friendprint

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// phase is where a round is in its lifecycle:
//
//	theme → roles → assign → reveal ⟲ → recap → standings
//
// and after the last round's standings, final. The reveal repeats once per
// role. A role whose lead is shared takes a detour before the next one:
//
//	reveal → defence → tieVote → verdict
//
// with one more defence → tieVote lap (sudden death) if that vote ties too.
//
// The brief's phase names map onto these: its THEME_VOTE is theme,
// ROLE_ASSIGNMENT is assign, ROLE_REVEAL is roles then reveal, TIEBREAKER is
// defence, tieVote and verdict, ROUND_SCORE is recap then standings, and
// FINAL_REVEAL and GAME_OVER are both final.
type phase int

const (
	phaseTheme     phase = iota // everyone votes for a theme
	phaseRoles                  // the theme's roles are shown; nobody can act
	phaseAssign                 // everyone fills in and locks their ballot
	phaseReveal                 // one role's count is shown
	phaseDefence                // tied players each write one word
	phaseTieVote                // the others vote between the tied players
	phaseVerdict                // the tie-break's result is shown
	phaseRecap                  // who earned what this round
	phaseStandings              // the leaderboard
	phaseFinal                  // the match is over; waiting for the host
)

func (p phase) String() string {
	switch p {
	case phaseTheme:
		return "theme"
	case phaseRoles:
		return "roles"
	case phaseAssign:
		return "assign"
	case phaseReveal:
		return "reveal"
	case phaseDefence:
		return "defence"
	case phaseTieVote:
		return "tieVote"
	case phaseVerdict:
		return "verdict"
	case phaseRecap:
		return "recap"
	case phaseStandings:
		return "standings"
	case phaseFinal:
		return "final"
	default:
		return "unknown"
	}
}

// result is what the room decided about one role. counts and leaders are
// filled in when the ballots close; the rest when the role is settled, which
// for a tied role is only after its tie-break.
type result struct {
	role string
	// counts is how many ballots gave the role to each player. Made once, at
	// the tally, and never written to again, so clones can share it.
	counts map[string]int
	// leaders are the players with the most votes, in cast order. One is a
	// winner, several a tie, none means nobody voted on this role.
	leaders []string

	winner   string // "" until settled, and for good when nobody voted
	tieBreak bool   // the lead was shared
	outcome  pb.TieOutcome
	// tieCounts is the tie-break vote that decided it. Made once.
	tieCounts map[string]int
	scorers   []string // whose ballot gave the role to the winner
	bonus     int      // the winner's tie-break bonus
}

// isTie reports whether the role still needs a tie-break.
func (r result) isTie() bool { return r.winner == "" && len(r.leaders) > 1 }

// tieBreak is the tie-break in progress for the role being revealed. The
// zero value means there is none.
type tieBreak struct {
	candidates []string // the tied players still here; only ever replaced
	sudden     bool     // this is the rerun after a tied tie-break vote
	words      map[string]string
	voters     []string // fixed as the vote opens; only ever replaced
	votes      map[string]string
}

// earnedRole records that a player was given a role, for the recap and the
// final titles.
type earnedRole struct {
	round  int // 0-based
	player string
	theme  string
	role   string
}

// state is one match of Friendprint. The room stores it as an opaque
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

	usedThemes map[string]bool // themes played so far this match
	banked     map[string]int  // points from the rounds already finished
	earned     []earnedRole    // every role handed out, in order
	endedEarly bool            // the match stopped before its end

	// ── round-level ──
	round int // 0-based
	phase phase

	// cast is who this round is about: the players here when it began. It
	// is fixed for the round, so nobody leaving mid-round changes how many
	// roles there are or who can be named on a ballot.
	cast        []string
	offers      []string          // the theme ids on offer; set once
	themeVotes  map[string]string // voter -> theme id
	theme       string            // the chosen theme's id
	themeCounts []int             // votes per offer, in offers' order; set once
	themeDrawn  bool              // the vote was tied, so the theme was drawn
	roles       []string          // this round's role ids, in reveal order; set once

	// ballots is voter -> (role id -> player id). An inner map is never
	// written into after it is stored: a save replaces it with a new one.
	ballots map[string]map[string]string
	locked  map[string]bool
	points  map[string]int // points earned so far this round

	results []result // one per role, in roles' order; set when ballots close
	cursor  int      // which of results is being revealed
	tie     tieBreak
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a slice or map field is only a small header pointing
// at shared storage, so `c := *s` alone would leave both states writing into
// the same maps. Each one a handler writes into is copied by hand.
//
// roster, present, cast, offers, themeCounts, roles and the tie-break's
// candidates and voters are never written into after they are made (they are
// only ever replaced), and neither are the inner maps of ballots or a
// result's counts, so those are shared.
func (s *state) clone() *state {
	c := *s
	c.usedThemes = maps.Clone(s.usedThemes)
	c.banked = maps.Clone(s.banked)
	// slices.Clone gives a fresh backing array, so appending to the clone's
	// slice cannot write into spare room the original's also points at.
	c.earned = slices.Clone(s.earned)
	c.themeVotes = maps.Clone(s.themeVotes)
	c.ballots = maps.Clone(s.ballots)
	c.locked = maps.Clone(s.locked)
	c.points = maps.Clone(s.points)
	// result's own maps and slices are write-once, so copying the structs is
	// enough to make results[i] = ... safe.
	c.results = slices.Clone(s.results)
	c.tie.words = maps.Clone(s.tie.words)
	c.tie.votes = maps.Clone(s.tie.votes)
	return &c
}

// isPresent reports whether id is still in the match.
func (s *state) isPresent(id string) bool {
	return slices.Contains(s.present, id)
}

// rng is a random source for one decision in the current round. It is derived
// from the match's seed, the round, the role being revealed and a purpose
// number, rather than kept as a live generator in the state, so that Advance
// stays a pure function: the same state always draws the same way, and a
// clone cannot disturb the original's sequence.
func (s *state) rng(purpose uint64) *rand.Rand {
	return rand.New(rand.NewPCG(s.seed, uint64(s.round)<<16|uint64(s.cursor)<<8|purpose))
}

// Purposes for rng, so two draws in one round never share a stream.
const (
	rngOffers    = 1
	rngThemeDraw = 2
	rngRoles     = 3
	rngChance    = 4
	rngFallback  = 5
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
