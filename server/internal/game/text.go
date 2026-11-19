package game

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// CleanText is what typed text becomes before any game rule looks at it:
// control characters dropped, runs of whitespace folded to one space, and the
// ends trimmed. Every game that takes free text from a phone runs it through
// here first, so "  hi\n\nthere " and "hi there" are the same answer
// everywhere.
//
// It does not escape HTML. The text goes out as a JSON string and every
// client renders it as text, never as markup, which is where escaping
// belongs.
func CleanText(s string) string {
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
