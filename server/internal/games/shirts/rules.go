package shirts

import "time"

// The table size. Three is the fewest for which a deal of other people's work
// and a vote between shirts mean anything; twelve is as many shirts as a
// showdown can get through in the time a party will sit for.
const (
	minPlayers = 3
	maxPlayers = 12

	// minToContinue is how few players a match carries on with once it has
	// started. Self-voting is allowed, so two people can still settle a
	// battle; one cannot.
	minToContinue = 2
)

// roundPlan is what one creation round asks of each player.
type roundPlan struct {
	drawings   int // drawings each player hands in
	sloganMin  int // slogans needed before a player can say they are done
	sloganMax  int // the most slogans a player can hand in
	handArt    int // drawings dealt to each player
	handSlogan int // slogans dealt to each player
}

// The rounds, from the spec. Round 2 asks for less because round 1's unused
// cards go back in the pool.
var roundPlans = []roundPlan{
	{drawings: 3, sloganMin: 4, sloganMax: 8, handArt: 2, handSlogan: 4},
	{drawings: 1, sloganMin: 2, sloganMax: 6, handArt: 2, handSlogan: 4},
}

// defaultRounds is how many creation rounds a match has when the host does not
// say.
const defaultRounds = 2

// roundCount clamps the host's option to what the game supports.
func roundCount(opt int32) int {
	switch {
	case opt <= 0:
		return defaultRounds
	case int(opt) > len(roundPlans):
		return len(roundPlans)
	default:
		return int(opt)
	}
}

// timings is how long each phase lasts. A struct rather than constants so a
// test can slow every clock down, and so a test can see which clock a phase
// armed.
type timings struct {
	intro       time.Duration
	perDrawing  time.Duration // drawing gets this much per drawing asked for
	slogans     time.Duration
	design      time.Duration
	gallery     time.Duration // the shirts are shown before the first battle
	battle      time.Duration
	rematch     time.Duration
	result      time.Duration
	roundWinner time.Duration
	// grace is added to every creation phase's clock, on top of the time
	// shown. A phone submits whatever is on its canvas when its own countdown
	// reaches zero, and that message needs a moment to arrive.
	grace time.Duration
	// settle is the pause once everyone is done, so "all in" registers on
	// screen before the phase moves on.
	settle time.Duration
}

var defaultTimings = timings{
	intro:       5 * time.Second,
	perDrawing:  60 * time.Second,
	slogans:     90 * time.Second,
	design:      90 * time.Second,
	gallery:     6 * time.Second,
	battle:      20 * time.Second,
	rematch:     15 * time.Second,
	result:      6 * time.Second,
	roundWinner: 10 * time.Second,
	grace:       2 * time.Second,
	settle:      1500 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate        = "shirts.too_late"
	codeNotPlaying     = "shirts.not_playing"
	codeWrongIndex     = "shirts.wrong_index"
	codeDrawingEmpty   = "shirts.drawing_empty"
	codeDrawingTooBig  = "shirts.drawing_too_big"
	codeDrawingBad     = "shirts.drawing_bad"
	codeSloganEmpty    = "shirts.slogan_empty"
	codeSloganTooLong  = "shirts.slogan_too_long"
	codeTooManySlogans = "shirts.too_many_slogans"
	codeTooFewSlogans  = "shirts.too_few_slogans"
	codeAlreadyDone    = "shirts.already_done"
	codeNotInHand      = "shirts.not_in_hand"
	codeLayoutBad      = "shirts.layout_bad"
	codeCannotVote     = "shirts.cannot_vote"
	codeAlreadyVoted   = "shirts.already_voted"
	codeNoSuchShirt    = "shirts.no_such_shirt"
	codeNotHost        = "shirts.not_host"
	codeMatchOver      = "shirts.match_over"
	codeNotOver        = "shirts.not_over"
)

// ideas are optional prompts for a player stuck on what to draw: keys the
// client translates. Each player gets a different few each round.
var ideas = []string{
	"cat", "dragon", "robot", "pizza", "ghost", "dinosaur", "alien", "cactus",
	"shark", "taco", "wizard", "volcano", "snail", "rocket", "banana", "octopus",
	"skeleton", "cloud", "frog", "unicorn", "burger", "moon", "bee", "penguin",
	"toaster", "mushroom", "crab", "sloth", "cupcake", "knight", "duck", "llama",
}
