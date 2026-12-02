package wordworks

import (
	"time"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// The table size, from the spec. Three is the fewest for which "a vote for
// anyone but yourself" still leaves a choice; ten is as many answers as a
// phone ballot shows comfortably.
const (
	minPlayers = 3
	maxPlayers = 10

	// minToContinue is how few players a match carries on with once it has
	// started. Below three, every ballot leaves its voter one answer to pick.
	minToContinue = 3

	// rounds is fixed: Interview, Office hypotheticals, Personal pitch.
	rounds = 3

	// warmupsEach is how many icebreakers each player answers per round.
	warmupsEach = 2
)

// Limits on what players type and build. Characters are runes, counted the
// way a browser counts them.
const (
	maxWarmupLength = 140
	maxWarmupWords  = 30
	// maxTileLength drops anything longer than a word: a pasted link, a
	// keyboard mash.
	maxTileLength = 24
	// maxHelpers is how many helper tiles ("the", "?") one answer may hold,
	// so an answer is mostly other people's words.
	maxHelpers = 4
	// sampleWords is how many of the round's words the pool beat shows.
	sampleWords = 40
	// galleryMax is how many answers the final screen shows.
	galleryMax = 5
)

// options is a match's setup after clamping: what the host asked for, made
// into something the game can run. Every field is a plain value.
type options struct {
	prompts     int // answer prompts per round, 1 to 3
	warmup      time.Duration
	answer      time.Duration
	vote        time.Duration
	minWords    int // per warm-up answer
	minTiles    int // per answer
	maxTiles    int
	poolSize    int
	helpers     bool // helper tiles are dealt
	consume     bool // a tile used in an answer is gone for the rest of the round
	family      bool
	named       bool // authors are shown during the vote
	voteChanges bool
	autoSubmit  bool
	scoring     scoring
	warmupSecs  int32 // the clocks as sent, clamped; for messages
	answerSecs  int32
	voteSecs    int32
}

// scoring is the points table, after clamping.
type scoring struct {
	vote, win, words, team int
	wordCredit, teamBonus  bool
	tieBonus               bool
}

// The defaults, from the spec's suggestions.
const (
	defaultPrompts       = 2
	defaultWarmupSeconds = 90
	defaultAnswerSeconds = 75
	defaultVoteSeconds   = 30
	defaultMinWords      = 5
	defaultMinTiles      = 2
	defaultMaxTiles      = 18
	defaultPoolSize      = 24

	defaultVotePoints = 1
	defaultWinBonus   = 3
	defaultWordPoints = 1
	defaultTeamBonus  = 1

	// teamSize is how many other players' words an answer needs for the
	// team bonus.
	teamSize = 3
)

// clamp turns one option into a value the game allows: 0 (or less) means the
// default, anything else is held between lo and hi.
func clamp(v int32, def, lo, hi int) int {
	switch n := int(v); {
	case n <= 0:
		return def
	case n < lo:
		return lo
	case n > hi:
		return hi
	default:
		return n
	}
}

// readOptions clamps the host's StartOptions to what the game supports.
func readOptions(o *pb.StartOptions) options {
	w := clamp(o.GetWarmupSeconds(), defaultWarmupSeconds, 45, 180)
	a := clamp(o.GetAnswerSeconds(), defaultAnswerSeconds, 45, 150)
	v := clamp(o.GetVoteSeconds(), defaultVoteSeconds, 15, 60)
	minTiles := clamp(o.GetMinAnswerTiles(), defaultMinTiles, 1, 5)
	// The most can never be below the fewest, or no answer could be valid.
	maxTiles := max(clamp(o.GetMaxAnswerTiles(), defaultMaxTiles, 6, 30), minTiles)

	sc := o.GetScoring() // nil-safe: the getters on a nil message return zeros
	return options{
		prompts:     clamp(o.GetPromptsPerRound(), defaultPrompts, 1, 3),
		warmup:      time.Duration(w) * time.Second,
		answer:      time.Duration(a) * time.Second,
		vote:        time.Duration(v) * time.Second,
		minWords:    clamp(o.GetMinWarmupWords(), defaultMinWords, 2, 10),
		minTiles:    minTiles,
		maxTiles:    maxTiles,
		poolSize:    clamp(o.GetPoolSize(), defaultPoolSize, 12, 40),
		helpers:     !o.GetNoHelperWords(),
		consume:     o.GetConsumeTiles(),
		family:      o.GetContent() == pb.ContentFilter_CONTENT_FILTER_FAMILY,
		named:       o.GetNamedAnswers(),
		voteChanges: o.GetVoteChanges(),
		autoSubmit:  !o.GetNoAutoSubmit(),
		scoring: scoring{
			vote:       clamp(sc.GetVotePoints(), defaultVotePoints, 1, 10),
			win:        clamp(sc.GetWinBonus(), defaultWinBonus, 1, 10),
			words:      clamp(sc.GetWordPoints(), defaultWordPoints, 1, 10),
			team:       clamp(sc.GetTeamBonus(), defaultTeamBonus, 1, 10),
			wordCredit: !sc.GetNoWordCredit(),
			teamBonus:  !sc.GetNoTeamBonus(),
			tieBonus:   !sc.GetNoTieBonus(),
		},
		warmupSecs: int32(w),
		answerSecs: int32(a),
		voteSecs:   int32(v),
	}
}

// poolFloor is the fewest tiles a pool may have before house words are
// added: half the pool, and never fewer than every answer of the round could
// need when tiles are used up.
func (o options) poolFloor() int {
	floor := max(o.poolSize/2, o.minTiles*o.prompts)
	return min(floor, o.poolSize)
}

// timings is how long the phases the host does not choose last. A struct
// rather than constants so a test can slow every clock down.
type timings struct {
	intro time.Duration
	pool  time.Duration // the beat while words are cut up and dealt
	// results is a base plus a beat per answer, so the main screen can turn
	// them over one at a time.
	results     time.Duration
	resultsEach time.Duration
	standings   time.Duration
	// grace is added to every clock a player types or builds against, on top
	// of the time shown, so a last-second submission still lands.
	grace time.Duration
	// settle is the pause once everyone is done, so "all in" registers on
	// screen before the phase moves on.
	settle time.Duration
	// override replaces every phase's clock when set. Only tests set it.
	override time.Duration
}

var defaultTimings = timings{
	intro:       5 * time.Second,
	pool:        5 * time.Second,
	results:     6 * time.Second,
	resultsEach: 2 * time.Second,
	standings:   8 * time.Second,
	grace:       2 * time.Second,
	settle:      1500 * time.Millisecond,
}

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeTooLate        = "wordworks.too_late"
	codeNotPlaying     = "wordworks.not_playing"
	codeAlreadyDone    = "wordworks.already_done"
	codePaused         = "wordworks.paused"
	codeNoSuchPrompt   = "wordworks.no_such_prompt"
	codeTextEmpty      = "wordworks.text_empty"
	codeTextTooLong    = "wordworks.text_too_long"
	codeTooFewWords    = "wordworks.too_few_words"
	codeTooManyWords   = "wordworks.too_many_words"
	codeTooFewTiles    = "wordworks.too_few_tiles"
	codeTooManyTiles   = "wordworks.too_many_tiles"
	codeDuplicateTile  = "wordworks.duplicate_tile"
	codeNotYourTile    = "wordworks.not_your_tile"
	codeTileSpent      = "wordworks.tile_spent"
	codeTooManyHelpers = "wordworks.too_many_helpers"
	codeOnlyHelpers    = "wordworks.only_helpers"
	codeCannotVote     = "wordworks.cannot_vote"
	codeAlreadyVoted   = "wordworks.already_voted"
	codeNoSuchAnswer   = "wordworks.no_such_answer"
	codeOwnAnswer      = "wordworks.own_answer"
	codeNotHost        = "wordworks.not_host"
	codeNotPaused      = "wordworks.not_paused"
	codeAlreadyPaused  = "wordworks.already_paused"
	codeMatchOver      = "wordworks.match_over"
	codeNotOver        = "wordworks.not_over"
)
