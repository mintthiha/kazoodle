package shirts

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

// phase is where a round is in its lifecycle:
//
//	creation round: intro → draw → slogans → design → gallery → (battle → battleResult)… → roundWinner
//	final:          intro → gallery → (battle → battleResult)… → roundWinner
//
// and after the last round winner, final. A showdown with a single shirt skips
// straight from design (or the final's intro) to its round winner, and one
// with no shirts at all names no winner.
type phase int

const (
	phaseIntro        phase = iota // the round is announced; nobody can act yet
	phaseDraw                      // everyone draws
	phaseSlogans                   // everyone writes slogans
	phaseDesign                    // everyone puts a shirt together from their hand
	phaseGallery                   // the showdown's shirts are shown before it starts
	phaseBattle                    // a vote between the shirt on stage and a challenger
	phaseBattleResult              // that vote's result
	phaseRoundWinner               // the showdown's last shirt standing
	phaseFinal                     // the match is over; waiting for the host
)

func (p phase) String() string {
	switch p {
	case phaseIntro:
		return "intro"
	case phaseDraw:
		return "draw"
	case phaseSlogans:
		return "slogans"
	case phaseDesign:
		return "design"
	case phaseGallery:
		return "gallery"
	case phaseBattle:
		return "battle"
	case phaseBattleResult:
		return "battle-result"
	case phaseRoundWinner:
		return "round-winner"
	case phaseFinal:
		return "final"
	default:
		return "unknown"
	}
}

// artCard is a drawing someone handed in. The *pb.Drawing is never changed
// once stored, so every state that holds it can share it.
type artCard struct {
	author  string
	drawing *pb.Drawing
}

// sloganCard is a slogan someone handed in.
type sloganCard struct {
	author string
	text   string
}

// hand is what one player was dealt for one design phase, as card ids.
type hand struct {
	art     []string
	slogans []string
}

// shirt is a finished shirt. artID or sloganID is "" when the player's hand had
// none of that kind to give.
type shirt struct {
	id       string
	round    int
	designer string
	artID    string
	sloganID string
	layout   *pb.Layout // never changed once stored
}

// battleRecord is the last settled battle, kept for the message that reveals
// it.
type battleRecord struct {
	number                         int // 1-based
	champion, challenger           string
	championVotes, challengerVotes int
	out                            outcome
}

// roundRecord is one finished showdown's winner, "" when it had no shirts.
type roundRecord struct {
	round   int
	shirtID string
	wins    int
}

// state is one match of Shirt Showdown. The room stores it as an opaque
// game.State; only this package reads it. Every handler treats the value it is
// given as read-only and returns a changed clone.
type state struct {
	// ── match-level ──
	roster  []string // every player the match started with, in join order; set once
	present []string // the players still here, in join order
	rounds  int      // creation rounds; the final, if any, is round index `rounds`
	seed    uint64   // see rng
	times   timings

	art      map[string]artCard    // every drawing handed in, by card id
	slogans  map[string]sloganCard // every slogan handed in, by card id
	used     map[string]bool       // card ids already printed on a shirt
	shirts   []shirt               // every shirt made, in the order made
	winners  []roundRecord         // each finished showdown's winner, in order
	best     int                   // the longest streak any shirt has had
	bestID   string                // and which shirt had it
	finalWon bool                  // the final showdown was played to its end

	// ── round-level ──
	round int // 0-based; equal to rounds during the final
	phase phase

	drawn     map[string]int      // player -> drawings handed in this round
	written   map[string][]string // player -> slogan card ids handed in this round
	doneWrite map[string]bool     // player -> said they have written enough
	hands     map[string]hand     // dealt as design opens; never changed after
	designed  map[string]string   // player -> the shirt they made this round

	show       showdown
	voters     []string          // who may vote in the open battle, fixed as it opens
	votes      map[string]string // voter -> shirt id, in the open battle
	last       battleRecord
	endedEarly bool // final only: the match stopped before its end
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a slice or map field is only a small header pointing
// at shared storage, so `c := *s` alone would leave both states writing into
// the same maps. Each one a handler changes is copied by hand.
//
// roster, hands and the showdown's order are never written into after they are
// made, and present and voters are only ever replaced (see without), so those
// are shared. The showdown copies its own map when it changes (see settle).
func (s *state) clone() *state {
	c := *s
	c.art = maps.Clone(s.art)
	c.slogans = maps.Clone(s.slogans)
	c.used = maps.Clone(s.used)
	// slices.Clone gives a fresh backing array, so appending to the clone's
	// slice cannot write into spare room the original's also points at.
	c.shirts = slices.Clone(s.shirts)
	c.winners = slices.Clone(s.winners)
	c.drawn = maps.Clone(s.drawn)
	c.written = make(map[string][]string, len(s.written))
	for p, ids := range s.written {
		c.written[p] = slices.Clone(ids)
	}
	c.doneWrite = maps.Clone(s.doneWrite)
	c.designed = maps.Clone(s.designed)
	c.votes = maps.Clone(s.votes)
	return &c
}

// plan is what the current creation round asks for. Meaningless in the
// final, which creates nothing.
func (s *state) plan() roundPlan {
	return roundPlans[min(s.round, len(roundPlans)-1)]
}

// isFinal reports whether the round being played is the final.
func (s *state) isFinal() bool {
	return s.round >= s.rounds
}

// isPresent reports whether id is still in the match.
func (s *state) isPresent(id string) bool {
	return slices.Contains(s.present, id)
}

// shirtByID finds a shirt made in this match.
func (s *state) shirtByID(id string) (shirt, bool) {
	for _, sh := range s.shirts {
		if sh.id == id {
			return sh, true
		}
	}
	return shirt{}, false
}

// rng is a random source for one decision in the current round. It is derived
// from the match's seed, the round and a purpose number, rather than kept as a
// live generator in the state, so that Advance stays a pure function: the same
// state always shuffles the same way, and a clone cannot disturb the original's
// sequence.
func (s *state) rng(purpose uint64) *rand.Rand {
	return rand.New(rand.NewPCG(s.seed, uint64(s.round)<<8|purpose))
}

// Purposes for rng, so two shuffles in one round never share a stream.
const (
	rngIdeas    = 1
	rngDealArt  = 2
	rngDealText = 3
	rngOrder    = 4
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
