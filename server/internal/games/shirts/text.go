package shirts

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
)

// maxSloganLength is the longest slogan accepted, in characters (runes, not
// bytes, so "é" counts as one the way it does in the browser). Long enough for
// a joke, short enough to read across a shirt from the sofa.
const maxSloganLength = 50

// cleanSlogan is what a typed slogan becomes before any rule looks at it:
// control characters dropped, runs of whitespace (newlines included) folded to
// one space, and the ends trimmed.
//
// It does not escape HTML. The text goes out as a JSON string and every client
// renders it as text, never as markup, which is where escaping belongs.
func cleanSlogan(s string) string {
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

// checkSlogan returns a *game.Rejected if text cannot be a slogan. text must
// already have been through cleanSlogan.
func checkSlogan(text string) error {
	if text == "" {
		return game.Reject(codeSloganEmpty, "a slogan can't be empty")
	}
	if utf8.RuneCountInString(text) > maxSloganLength {
		return game.Reject(codeSloganTooLong, "slogan is over %d characters", maxSloganLength)
	}
	return nil
}
