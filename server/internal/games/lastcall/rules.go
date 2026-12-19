package lastcall

import (
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// The table size, from the spec.
const (
	minPlayers = 3
	maxPlayers = 12

	// minToContinue is how few players a match carries on with once it has
	// started. A race needs two.
	minToContinue = 2
)

// Money, from the spec's suggestions. It is progress and a tie-break; only the
// Escape decides who wins.
const (
	rewardTrivia   = 1000
	rewardTile     = 50  // per right tile in the memory vault, less the wrong ones
	rewardLetter   = 100 // per letter of a valid word
	rewardSum      = 25  // per right sum
	rewardPoisoner = 500 // per player who drank a glass you poisoned
	rewardBet      = 250 // for a right bet on who dies
	rewardCategory = 500 // for an escape category judged without a mistake
)

// options is a match's setup after clamping: what the host asked for, made
// into something the game can run.
type options struct {
	minRounds int // trivia rounds before the Escape can begin
	maxRounds int // trivia rounds before it must
	question  time.Duration
	disabled  []pb.Challenge // left out of the pool; never written into
}

const (
	defaultMaxRounds       = 9
	defaultQuestionSeconds = 15
)

// clamp turns one option into a value the game allows: 0 (or less) means the
// default, anything else is held between lo and hi.
func clamp(v int32, def, lo, hi int) int {
	if v <= 0 {
		return def
	}
	return min(max(int(v), lo), hi)
}

// readOptions clamps the host's StartOptions to what the game supports.
func readOptions(o *pb.StartOptions) options {
	most := clamp(o.GetMaxRounds(), defaultMaxRounds, 3, 15)
	return options{
		minRounds: most * 2 / 3,
		maxRounds: most,
		question:  time.Duration(clamp(o.GetQuestionSeconds(), defaultQuestionSeconds, 10, 30)) * time.Second,
		disabled:  slices.Clone(o.GetDisabled()),
	}
}

// safeLimit is how many rounds in a row all the living can be right before
// they are sent down anyway. The spec says two, and to raise it for very small
// tables, where two right answers in a row is nothing unusual.
func safeLimit(players int) int {
	if players <= 4 {
		return 3
	}
	return 2
}

// timings is how long everything the host does not choose lasts. A struct
// rather than constants so a test can slow every clock down.
type timings struct {
	intro         time.Duration
	reveal        time.Duration
	floorIntro    time.Duration
	results       time.Duration
	escapeIntro   time.Duration
	escape        time.Duration
	escapeResults time.Duration
	// floorReveal is a base plus a beat per player at risk, so the main
	// screen can turn them over one at a time.
	floorReveal     time.Duration
	floorRevealEach time.Duration
	// grace is added to every clock a player acts against, on top of the
	// time shown, so a last-second answer still lands.
	grace time.Duration
	// settle is the pause once everyone is done, so "all in" registers on
	// screen before the phase moves on.
	settle time.Duration
	// override replaces every phase's clock when set. Only tests set it.
	override time.Duration
}

var defaultTimings = timings{
	intro:           8 * time.Second,
	reveal:          8 * time.Second,
	floorIntro:      10 * time.Second,
	results:         6 * time.Second,
	escapeIntro:     11 * time.Second,
	escape:          15 * time.Second,
	escapeResults:   8 * time.Second,
	floorReveal:     8 * time.Second,
	floorRevealEach: time.Second,
	grace:           1500 * time.Millisecond,
	settle:          1200 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate       = "lastcall.too_late"
	codeNotPlaying    = "lastcall.not_playing"
	codeAlreadyDone   = "lastcall.already_done"
	codePaused        = "lastcall.paused"
	codeNotYours      = "lastcall.not_yours"
	codeBadMove       = "lastcall.bad_move"
	codeBadLetters    = "lastcall.bad_letters"
	codeLocked        = "lastcall.locked"
	codeTextEmpty     = "lastcall.text_empty"
	codeTextTooLong   = "lastcall.text_too_long"
	codeDrawingEmpty  = "lastcall.drawing_empty"
	codeDrawingTooBig = "lastcall.drawing_too_big"
	codeOwnEntry      = "lastcall.own_entry"
	codeNotHost       = "lastcall.not_host"
	codeNotPaused     = "lastcall.not_paused"
	codeAlreadyPaused = "lastcall.already_paused"
	codeMatchOver     = "lastcall.match_over"
	codeNotOver       = "lastcall.not_over"
)
