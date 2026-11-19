package meltdown

import (
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

// checkText returns a *game.Rejected if text is empty or longer than max
// characters. text must already have been through game.CleanText. Characters are
// counted as runes, so "é" or an emoji counts as one, the way the browser's
// counter shows it.
func checkText(text string, max int) error {
	if text == "" {
		return game.Reject(codeTextEmpty, "text can't be empty")
	}
	if utf8.RuneCountInString(text) > max {
		return game.Reject(codeTextTooLong, "text is over %d characters", max)
	}
	return nil
}
