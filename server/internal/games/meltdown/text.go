package meltdown

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

// cleanText is what typed text becomes before any rule looks at it: control
// characters dropped, runs of whitespace (newlines included) folded to one
// space, and the ends trimmed. Answers and twists both go through it, so a
// post never carries a stray line break onto the main screen.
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

// checkText returns a *game.Rejected if text is empty or longer than max
// characters. text must already have been through cleanText. Characters are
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
