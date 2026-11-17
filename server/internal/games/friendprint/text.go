package friendprint

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

// cleanText is what typed text becomes before any rule looks at it: control
// characters dropped, runs of whitespace folded to one space, and the ends
// trimmed.
//
// It does not escape HTML. The text goes out as a JSON string and every
// client renders it as text, never as markup, which is where escaping
// belongs.
func cleanText(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			space = true
		case unicode.IsControl(r) || r == utf8.RuneError:
			// Dropped: invisible, and a broken byte would make the message
			// unmarshalable for everyone it is sent to.
		default:
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		}
	}
	return b.String()
}

// checkWord returns a *game.Rejected unless word is a one-word defence: not
// empty, no spaces, at most maxDefenceLength characters. word must already
// have been through cleanText. Characters are counted as runes, so "é" counts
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
