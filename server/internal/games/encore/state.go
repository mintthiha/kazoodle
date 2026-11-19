package encore

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// phase is where the season is:
//
//	casting → cast → [ intro → write → answers → vote → result
//	  → advantage → elimVote (→ elimVote again as a runoff)
//	  → elimResult → goodbye → reentry ] × 5 → final
//
// vote is skipped when there are fewer than two answers to choose between,
// advantage when nobody holds one that needs aiming, and goodbye and reentry
// when the contestant voted out has left the room.
//
// The brief's phase names map onto these: LOBBY is casting, CAST_REVEAL is
// cast, ROUND_INTRO intro, SUBMISSIONS write, ANSWER_REVEAL answers,
// CHALLENGE_VOTING vote, CHALLENGE_RESULT result, ADVANTAGE_SELECTION
// advantage, ELIMINATION_VOTING elimVote, ELIMINATION_RESULT elimResult,
// GOODBYE_MESSAGE goodbye, RE_ENTRY reentry, and FINAL_SCOREBOARD and
// GAME_OVER are both final.
type phase int

const (
	phaseCasting    phase = iota // everyone picks a look and a defining detail
	phaseCast                    // the cast is introduced; nobody can act
	phaseIntro                   // the round's challenge and prompt
	phaseWrite                   // everyone answers
	phaseAnswers                 // the answers are shown
	phaseVote                    // everyone votes for a favourite answer
	phaseResult                  // votes, points and the advantage
	phaseAdvantage               // winners aim their advantage
	phaseElimVote                // everyone votes someone out
	phaseElimResult              // who was voted out
	phaseGoodbye                 // they write a parting line
	phaseReentry                 // they come back as someone new
	phaseFinal                   // the season is over; waiting for the host
)

func (p phase) String() string {
	names := [...]string{"casting", "cast", "intro", "write", "answers", "vote", "result",
		"advantage", "elimVote", "elimResult", "goodbye", "reentry", "final"}
	if int(p) < len(names) {
		return names[p]
	}
	return "unknown"
}

// profile is what a player picked in casting.
type profile struct {
	tag    string
	lookID string
}

// contestant is how the show presents a player right now. A value type with
// no maps or slices inside, so copying one copies all of it.
type contestant struct {
	nameFormat string // a pattern holding "{name}"
	tag        string
	lookID     string
	version    int // 1, then one more per recast
}

// answer is one challenge answer. Its id says nothing about who wrote it:
// ids follow display order, which in the anonymous round is shuffled.
type answer struct {
	id     string
	author string
	text   string // "" when the author did not answer in time
}

// scoreNews is one change to one player's score, waiting to be told to them.
type scoreNews struct {
	player string
	score  int
	delta  int
	reason pb.ScoreReason
}

// state is one season of Encore House. The room stores it as an opaque
// game.State; only this package reads it. Every handler treats the value it
// is given as read-only and returns a changed clone.
type state struct {
	// ── season-level ──
	roster  []string // every player the season started with, in join order; set once
	present []string // the players still here, in join order; only ever replaced
	opts    options
	times   timings
	locale  string
	seed    uint64

	tagOffers  []string // the casting details on offer, in the season's language; set once
	advantages []pb.Advantage
	profiles   map[string]profile
	cast       map[string]contestant
	scores     map[string]int
	recasts    map[string]int
	endedEarly bool

	// news is the score changes made by the step being handled, for enter to
	// tell each player about privately. clone empties it, so it only ever
	// holds what this one step did.
	news []scoreNews

	// ── round-level ──
	round int // 0-based
	phase phase

	// players is who this round is about: the players here when it began.
	players []string
	prompt  string // in the season's language
	// pairs is writer → partner in the connections round, and pairOrder the
	// writers in the order their answers are shown. Both set once.
	pairs     map[string]string
	pairOrder []string

	drafts      map[string]string // writer → answer as it stands
	answers     []answer          // set when writing closes; only ever replaced
	voters      []string          // who may vote on the answers; set once
	votes       map[string]string // voter → answer id
	voteSkipped bool
	answerVotes map[string]int // answer id → votes; set once
	winners     []string       // the author of the top answer, 0 or 1; set once
	winnerDrawn bool           // the top was tied and the winner was drawn

	// holders is holder → target of this round's advantage, "" until used.
	holders map[string]string
	// plays are the advantages used, fixed as the elimination vote opens.
	plays []play

	// The elimination. candidates, protected, blocked and elimVoters are set
	// as each vote opens and only ever replaced.
	candidates  []string
	protected   []string
	blocked     []string
	cancels     map[string]int // contestant → votes against them thrown out; set once
	elimVoters  []string
	runoff      bool
	elimVotes   map[string]string // voter → contestant, for the vote that is open
	firstVotes  map[string]string // the first vote, kept once a runoff opens; set once
	firstTally  map[string]int    // set once
	runoffTally map[string]int    // set once
	eliminated  string
	drawn       bool
	goodbye     string
	goodbyeSent bool
	before      contestant
	after       contestant
}

// clone returns a copy that is safe to change. A Go assignment of a struct
// copies its fields, but a map or slice field is only a small header pointing
// at shared storage, so `c := *s` alone would leave both states writing into
// the same maps. Every map a handler writes into is copied by hand; the
// fields marked "set once" or "only ever replaced" are never written into,
// so sharing them is safe.
func (s *state) clone() *state {
	c := *s
	c.profiles = maps.Clone(s.profiles)
	c.cast = maps.Clone(s.cast)
	c.scores = maps.Clone(s.scores)
	c.recasts = maps.Clone(s.recasts)
	c.drafts = maps.Clone(s.drafts)
	c.votes = maps.Clone(s.votes)
	c.holders = maps.Clone(s.holders)
	c.elimVotes = maps.Clone(s.elimVotes)
	c.news = nil
	return &c
}

// isPresent reports whether id is still in the season.
func (s *state) isPresent(id string) bool {
	return slices.Contains(s.present, id)
}

// rng is a random source for one decision. It is derived from the season's
// seed, the round and a purpose number rather than kept as a live generator,
// so Advance stays a pure function: the same state always draws the same way.
func (s *state) rng(purpose uint64) *rand.Rand {
	return rand.New(rand.NewPCG(s.seed, uint64(s.round)<<8|purpose))
}

// Purposes for rng, so two draws never share a stream.
const (
	rngTags       = 1
	rngDefaults   = 2
	rngAdvantages = 3
	rngPrompt     = 4
	rngPairs      = 5
	rngShuffle    = 6
	rngDraw       = 7
	rngRecast     = 8
	rngWinner     = 9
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

// intersect returns the ids in a that are also in b, in a's order.
func intersect(a, b []string) []string {
	out := make([]string, 0, len(a))
	for _, x := range a {
		if slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}
