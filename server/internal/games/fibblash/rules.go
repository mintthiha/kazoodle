package fibblash

import (
	"github.com/mintthiha/party-games/server/internal/game"
)

// The table size. Three is the fewest that makes a vote mean anything; twelve
// is the most a ballot of lies plus the truth can label (see choiceIDs) and the
// most a phone screen of answers can show.
const (
	minPlayers = 3
	maxPlayers = 12
)

// Rejection codes a client translates into a sentence. See game.Rejected.
const (
	codeAnswerEmpty     = "fibblash.answer_empty"
	codeAnswerTooLong   = "fibblash.answer_too_long"
	codeAnswerIsTruth   = "fibblash.answer_is_truth"
	codeAlreadyAnswered = "fibblash.already_answered"
	codeTooLate         = "fibblash.too_late"
	codeNotPlaying      = "fibblash.not_playing"
	codeCannotVote      = "fibblash.cannot_vote"
	codeAlreadyVoted    = "fibblash.already_voted"
	codeNoSuchChoice    = "fibblash.no_such_choice"
	codeOwnChoice       = "fibblash.own_choice"
	codeNotHost         = "fibblash.not_host"
	codeMatchOver       = "fibblash.match_over"
	codeNotOver         = "fibblash.not_over"
)

// The languages the bank is written in.
var locales = []string{"en", "fr"}

// matchLocale picks the one language the whole match is played in, English
// being the fallback. See game.MatchLocale.
func matchLocale(players []game.Player) string {
	return game.MatchLocale(players, locales)
}
