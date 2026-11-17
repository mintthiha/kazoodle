package friendprint

import (
	"time"

	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// The table size. Three is the fewest for which a ballot is a choice and a
// tie-break has someone to vote in it; twelve is as many roles as a phone
// ballot stays usable for, and as many as a theme has.
const (
	minPlayers = 3
	maxPlayers = 12

	// minToContinue is how few players a match carries on with once it has
	// started. Below three there is no room left to disagree in.
	minToContinue = 3

	// themesOffered is how many themes each round's vote chooses between.
	themesOffered = 3
)

// Scoring, from the design brief. Receiving a role pays nothing by itself:
// you score by reading the room, and by winning a tie-break.
const (
	pointsPerMatch = 1 // your ballot gave a role to the player who got it
	tieBreakBonus  = 2 // you won a tie-break vote
)

// maxDefenceLength is the longest one-word defence, in characters (runes, the
// way a browser counts them).
const maxDefenceLength = 20

const (
	minRounds     = 2
	maxRounds     = 4
	defaultRounds = 3

	defaultSecondsPerRole = 10
	minSecondsPerRole     = 5
	maxSecondsPerRole     = 20
)

// options is a match's setup after clamping: what the host asked for, made
// into something the game can run.
type options struct {
	rounds int
	// perRole is added to the matching clock for every role on the ballot,
	// so a table of twelve gets longer than a table of three.
	perRole time.Duration
}

// readOptions clamps the host's StartOptions to what the game supports. Zero
// means "the default" for both fields.
func readOptions(o *pb.StartOptions) options {
	rounds := int(o.GetRounds())
	if rounds <= 0 {
		rounds = defaultRounds
	}
	rounds = min(max(rounds, minRounds), maxRounds)

	perRole := int(o.GetSecondsPerRole())
	if perRole <= 0 {
		perRole = defaultSecondsPerRole
	}
	perRole = min(max(perRole, minSecondsPerRole), maxSecondsPerRole)

	return options{rounds: rounds, perRole: time.Duration(perRole) * time.Second}
}

// timings is how long each phase lasts. A struct rather than constants so a
// test can slow every clock down.
type timings struct {
	themeVote time.Duration
	// roles is the look at the theme's roles before matching opens: a base
	// plus a beat per role, since there is one more card to read per player.
	roles     time.Duration
	rolesEach time.Duration
	// assignBase is the matching clock before the per-role time is added.
	assignBase time.Duration
	reveal     time.Duration // one role's result
	defence    time.Duration // tied players write their word
	tieVote    time.Duration
	verdict    time.Duration // a tie-break's result
	recap      time.Duration
	recapEach  time.Duration
	standings  time.Duration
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
	themeVote:  20 * time.Second,
	roles:      6 * time.Second,
	rolesEach:  1 * time.Second,
	assignBase: 30 * time.Second,
	reveal:     8 * time.Second,
	defence:    25 * time.Second,
	tieVote:    20 * time.Second,
	verdict:    7 * time.Second,
	recap:      6 * time.Second,
	recapEach:  1 * time.Second,
	standings:  8 * time.Second,
	grace:      2 * time.Second,
	settle:     1500 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate         = "friendprint.too_late"
	codeNotPlaying      = "friendprint.not_playing"
	codeAlreadyDone     = "friendprint.already_done"
	codeNoSuchTheme     = "friendprint.no_such_theme"
	codeBallotLocked    = "friendprint.ballot_locked"
	codeUnknownRole     = "friendprint.unknown_role"
	codeUnknownPlayer   = "friendprint.unknown_player"
	codeDuplicatePlayer = "friendprint.duplicate_player"
	codeIncomplete      = "friendprint.ballot_incomplete"
	codeNotCandidate    = "friendprint.not_candidate"
	codeWordEmpty       = "friendprint.word_empty"
	codeWordTooLong     = "friendprint.word_too_long"
	codeOneWord         = "friendprint.one_word"
	codeCannotVote      = "friendprint.cannot_vote"
	codeNoSuchCandidate = "friendprint.no_such_candidate"
	codeOwnVote         = "friendprint.own_vote"
	codeNotHost         = "friendprint.not_host"
	codeMatchOver       = "friendprint.match_over"
	codeNotOver         = "friendprint.not_over"
)
