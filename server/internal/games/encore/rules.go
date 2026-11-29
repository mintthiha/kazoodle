package encore

import (
	"time"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// The table size: four to nine contestants, as the Comeback Club spec asks.
// Four is the fewest at which the pairing round, the finale vote and an
// elimination all leave real choices; nine keeps the answer ballot readable
// on a phone.
const (
	minPlayers = 4
	maxPlayers = 9

	// minToContinue is how few players a season carries on with once it has
	// started. Lower than minPlayers on purpose: three is still a game (every
	// vote still has a choice), and ending a season because one phone left
	// would punish everyone else.
	minToContinue = 3
)

// Lengths, in characters (runes, the way a browser counts them).
const (
	maxTagLength     = 32 // a defining detail written in casting
	maxGoodbyeLength = 80
	maxSpeechLength  = 120

	// tagsOffered is how many defining details casting offers to pick from.
	tagsOffered = 6
)

// scoringRules is every number the scoring uses, in one place, so playtesting
// can tune them without hunting through the code. The brief asked for exactly
// this.
type scoringRules struct {
	start          int // every contestant's score as the season opens
	perVote        int // each vote your challenge answer gets
	correctVote    int // you voted for the contestant who was eliminated
	recastPenalty  int // you were voted out (scores never go below zero)
	advantageBonus int // what the Bonus Points advantage hands out
	winnerBonus    int // your answer was the most voted, alone or tied
	finaleVote     int // each finale vote for you
}

var scoring = scoringRules{
	start:          5,
	perVote:        1,
	correctVote:    1,
	recastPenalty:  2,
	advantageBonus: 2,
	winnerBonus:    2,
	finaleVote:     2,
}

// challenge is one round of the season: what kind it is, where its prompts
// live in content.json, how long writing runs at the standard pace, and the
// longest answer it takes.
type challenge struct {
	kind      pb.RoundKind
	key       string
	write     time.Duration
	maxLength int
}

// season is the five rounds, in the order they are played.
var season = []challenge{
	{pb.RoundKind_ROUND_KIND_PREMIERE, "premiere", 60 * time.Second, 100},
	{pb.RoundKind_ROUND_KIND_CONNECTIONS, "connections", 60 * time.Second, 100},
	{pb.RoundKind_ROUND_KIND_ANONYMOUS, "anonymous", 40 * time.Second, 70},
	{pb.RoundKind_ROUND_KIND_ACCUSATION, "accusation", 75 * time.Second, 120},
	{pb.RoundKind_ROUND_KIND_FINALE, "finale", 60 * time.Second, 120},
}

const (
	defaultPace = 100
	minPace     = 50
	maxPace     = 200
)

// options is a season's setup after clamping.
type options struct {
	// pace scales every writing clock, as a percentage.
	pace int
}

// readOptions clamps the host's StartOptions to what the game supports. Zero
// means "the default".
func readOptions(o *pb.StartOptions) options {
	pace := int(o.GetPacePercent())
	if pace <= 0 {
		pace = defaultPace
	}
	return options{pace: min(max(pace, minPace), maxPace)}
}

// timings is how long each phase lasts. A struct rather than constants so a
// test can slow every clock down.
type timings struct {
	casting time.Duration
	// cast is the cast reveal: a base plus a beat per contestant.
	cast     time.Duration
	castEach time.Duration
	intro    time.Duration
	// answers shows the answers before the vote: a base plus a beat each.
	answers     time.Duration
	answersEach time.Duration
	vote        time.Duration
	result      time.Duration
	advantage   time.Duration
	elimVote    time.Duration
	runoff      time.Duration
	elimResult  time.Duration
	goodbye     time.Duration
	reentry     time.Duration
	finaleVote  time.Duration
	// grace is added to the clocks a player taps or types against, on top of
	// the time shown, so a last-second message has a moment to arrive.
	grace time.Duration
	// settle is the pause once everyone is done, so "all in" registers on
	// screen before the phase moves on.
	settle time.Duration
	// override replaces every phase's length when set. Only tests set it.
	override time.Duration
}

var defaultTimings = timings{
	casting:     45 * time.Second,
	cast:        4 * time.Second,
	castEach:    1 * time.Second,
	intro:       7 * time.Second,
	answers:     3 * time.Second,
	answersEach: 2500 * time.Millisecond,
	vote:        25 * time.Second,
	result:      12 * time.Second,
	advantage:   20 * time.Second,
	elimVote:    25 * time.Second,
	runoff:      20 * time.Second,
	elimResult:  10 * time.Second,
	goodbye:     20 * time.Second,
	reentry:     12 * time.Second,
	finaleVote:  30 * time.Second,
	grace:       2 * time.Second,
	settle:      1500 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate         = "encore.too_late"
	codeNotPlaying      = "encore.not_playing"
	codeAlreadyDone     = "encore.already_done"
	codeTagEmpty        = "encore.tag_empty"
	codeTagTooLong      = "encore.tag_too_long"
	codeNoSuchLook      = "encore.no_such_look"
	codeAnswerEmpty     = "encore.answer_empty"
	codeAnswerTooLong   = "encore.answer_too_long"
	codeCannotVote      = "encore.cannot_vote"
	codeNoSuchAnswer    = "encore.no_such_answer"
	codeOwnAnswer       = "encore.own_answer"
	codeNoAdvantage     = "encore.no_advantage"
	codeBadTarget       = "encore.bad_target"
	codeNoSuchCandidate = "encore.no_such_candidate"
	codeOwnVote         = "encore.own_vote"
	codeNotEliminated   = "encore.not_eliminated"
	codeGoodbyeEmpty    = "encore.goodbye_empty"
	codeGoodbyeTooLong  = "encore.goodbye_too_long"
	codeNotHost         = "encore.not_host"
	codeMatchOver       = "encore.match_over"
	codeNotOver         = "encore.not_over"
	codeTargetNeeded    = "encore.target_needed"
	codeNotWinner       = "encore.not_winner"
	codeSpeechEmpty     = "encore.speech_empty"
	codeSpeechTooLong   = "encore.speech_too_long"
	codeNoMorePrompts   = "encore.no_more_prompts"
)
