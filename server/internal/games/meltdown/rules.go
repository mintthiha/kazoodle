package meltdown

import (
	"time"

	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

// The table size. Three is the fewest for which "someone else's answer" and
// "a vote for anyone but yourself" both still leave a choice; twelve is as
// many posts as a phone ballot and a TV grid can show at once.
const (
	minPlayers = 3
	maxPlayers = 12

	// minToContinue is how few players a match carries on with once it has
	// started. Below three, every ballot leaves its voter one post to pick, so
	// the vote stops meaning anything and the match ends.
	minToContinue = 3
)

// Scoring, from the spec. Each vote a post gets pays its twister and, less,
// the person whose words or picture it used. The round's most-voted post (or
// posts, on a tie) pays a bonus on top, and the last round counts double.
const (
	pointsPerVoteTwister = 100
	pointsPerVoteAuthor  = 20
	bestBurnTwister      = 150
	bestBurnAuthor       = 30
	lastRoundMultiplier  = 2
)

// Text limits, in characters (runes, the way a browser counts them).
const (
	maxAnswerLength = 120
	// galleryMax is how many posts the final screen shows.
	galleryMax = 8
)

// options is a match's setup after clamping: what the host asked for, made
// into something the game can run.
type options struct {
	rounds         int  // 3 or 4
	pictureRound   bool // the last round is the picture round
	family         bool // edgy questions left out
	answer, twist  time.Duration
	vote           time.Duration
	answerSecs     int32 // as the host sent them, clamped; for messages
	twistSecs      int32
	voteSecs       int32
	pictureChoices int // pictures offered to each player in the picture round
}

const (
	defaultRounds = 4

	defaultAnswerSeconds = 60
	defaultTwistSeconds  = 75
	defaultVoteSeconds   = 30
)

// clampSeconds turns a host's clock option into seconds the game allows: 0
// means the default, anything else is held between lo and hi.
func clampSeconds(v int32, def, lo, hi int32) int32 {
	switch {
	case v <= 0:
		return def
	case v < lo:
		return lo
	case v > hi:
		return hi
	default:
		return v
	}
}

// readOptions clamps the host's StartOptions to what the game supports.
func readOptions(o *pb.StartOptions) options {
	rounds := defaultRounds
	if r := o.GetRounds(); r == 3 || r == 4 {
		rounds = int(r)
	} else if r > 0 && r < 3 {
		rounds = 3
	}
	a := clampSeconds(o.GetAnswerSeconds(), defaultAnswerSeconds, 30, 120)
	tw := clampSeconds(o.GetTwistSeconds(), defaultTwistSeconds, 30, 150)
	v := clampSeconds(o.GetVoteSeconds(), defaultVoteSeconds, 15, 60)
	return options{
		rounds:         rounds,
		pictureRound:   !o.GetNoPictureRound(),
		family:         o.GetContent() == pb.ContentFilter_CONTENT_FILTER_FAMILY,
		answer:         time.Duration(a) * time.Second,
		twist:          time.Duration(tw) * time.Second,
		vote:           time.Duration(v) * time.Second,
		answerSecs:     a,
		twistSecs:      tw,
		voteSecs:       v,
		pictureChoices: 2,
	}
}

// timings is how long the phases the host does not choose last. A struct
// rather than constants so a test can slow every clock down.
type timings struct {
	intro   time.Duration
	pick    time.Duration // the picture round's choice of two
	shuffle time.Duration // the beat while answers are handed out
	// results is the reveal: a base, plus a beat per post so the main screen
	// can turn them over one at a time.
	results     time.Duration
	resultsEach time.Duration
	standings   time.Duration
	// grace is added to every clock a player types against, on top of the
	// time shown. A phone sends whatever is in its box when its own countdown
	// reaches zero, and that message needs a moment to arrive.
	grace time.Duration
	// settle is the pause once everyone is done, so "all in" registers on
	// screen before the phase moves on.
	settle time.Duration
	// override replaces the host's three clocks when set. Only tests set it.
	override time.Duration
}

var defaultTimings = timings{
	intro:       5 * time.Second,
	pick:        25 * time.Second,
	shuffle:     4 * time.Second,
	results:     6 * time.Second,
	resultsEach: 3 * time.Second,
	standings:   8 * time.Second,
	grace:       2 * time.Second,
	settle:      1500 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate      = "meltdown.too_late"
	codeNotPlaying   = "meltdown.not_playing"
	codeAlreadyDone  = "meltdown.already_done"
	codeTextEmpty    = "meltdown.text_empty"
	codeTextTooLong  = "meltdown.text_too_long"
	codeNotOffered   = "meltdown.not_offered"
	codeNoTask       = "meltdown.no_task"
	codeCannotVote   = "meltdown.cannot_vote"
	codeAlreadyVoted = "meltdown.already_voted"
	codeNoSuchPost   = "meltdown.no_such_post"
	codeOwnPost      = "meltdown.own_post"
	codeNotHost      = "meltdown.not_host"
	codeMatchOver    = "meltdown.match_over"
	codeNotOver      = "meltdown.not_over"
)
