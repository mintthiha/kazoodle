package friendprint

import (
	"strings"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

// checkWord returns a *game.Rejected unless word is a one-word defence: not
// empty, no spaces, at most maxDefenceLength characters. word must already
// have been through game.CleanText. Characters are counted as runes, so "é" counts
// as one, the way the browser's counter shows it. A hyphen or an apostrophe
// is fine: "never-late" is one word for this game's purposes.
func checkWord(word string) error {
	switch {
	case word == "":
		return game.Reject(codeWordEmpty, "the defence is empty")
	case strings.Contains(word, " "):
		return game.Reject(codeOneWord, "the defence is more than one word")
	case utf8.RuneCountInString(word) > maxDefenceLength:
		return game.Reject(codeWordTooLong, "the defence is over %d characters", maxDefenceLength)
	}
	return nil
}
