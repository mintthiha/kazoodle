package wordworks

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// This file is how typed text becomes tiles and tiles become a sentence
// again. Nothing here knows about players or rounds, so all of it is tested
// on plain strings.
//
// The rules, so every tile is cut the same way:
//   - A word is whatever sits between spaces.
//   - Punctuation at either end of a word is dropped: "dog," is "dog" and
//     "(really)" is "really". Inside a word it stays: "don't", "self-made".
//     Symbols and emoji are not punctuation, so "$5" and "🍕" stay tiles.
//   - The first word of a sentence loses its capital, unless the rest of it
//     is capitals too ("NASA") or it is "I": a tile is going to move into
//     the middle of someone else's sentence. The finished answer gets its
//     capital back when it is joined.
//   - A word longer than maxTileLength is dropped: that is a link or a
//     keyboard mash, not a word.

// tile is one tile in play this round. Every field is a plain value, so
// copying a tile copies all of it.
type tile struct {
	id       string
	text     string
	kind     pb.TileKind
	source   string // the player who wrote it; "" for house and helper tiles
	response string // which of their warm-up answers; "" likewise
}

// tokenize cuts one warm-up answer into the words that become its tiles.
// text should already have been through game.CleanText.
func tokenize(text string) []string {
	var out []string
	sentenceStart := true
	for _, field := range strings.Fields(text) {
		word := strings.TrimFunc(field, unicode.IsPunct)
		// Whether the next word starts a sentence depends on this field as
		// typed, before its punctuation went. A closing quote or bracket
		// after the full stop does not hide it: `"Hi!"` ends a sentence.
		next := strings.ContainsAny(lastRune(strings.TrimRight(field, `"'”’»)]`)), ".!?")
		if word != "" && utf8.RuneCountInString(word) <= maxTileLength {
			if sentenceStart {
				word = uncapitalize(word)
			}
			out = append(out, word)
		}
		sentenceStart = next
	}
	return out
}

// countWords is how many tiles a warm-up answer would give: what the minimum
// and maximum word counts are measured in.
func countWords(text string) int {
	return len(tokenize(text))
}

// lastRune is the last character of s, as a string ("" for "").
func lastRune(s string) string {
	r, size := utf8.DecodeLastRuneInString(s)
	if size == 0 {
		return ""
	}
	return string(r)
}

// uncapitalize lowers a word's first letter when it is only capitalised
// because it starts a sentence: "My" becomes "my", but "I", "I'm", "NASA" and
// "iPhone" are left alone.
func uncapitalize(word string) string {
	if word == "I" || strings.HasPrefix(word, "I'") || strings.HasPrefix(word, "I’") {
		return word
	}
	first, size := utf8.DecodeRuneInString(word)
	if !unicode.IsUpper(first) {
		return word
	}
	rest := word[size:]
	if strings.IndexFunc(rest, unicode.IsUpper) >= 0 {
		return word // capitals inside: an acronym or a brand, as typed
	}
	return string(unicode.ToLower(first)) + rest
}

// isBlocked reports whether a family match drops this word. The comparison
// ignores case, so "Merde" is caught like "merde".
func isBlocked(word, locale string) bool {
	return slices.Contains(content.Blocked.in(locale), strings.ToLower(word))
}

// attaches reports whether a tile joins the word before it without a space:
// the punctuation helper tiles.
func attaches(text string) bool {
	switch text {
	case ".", ",", "!", "?":
		return true
	default:
		return false
	}
}

// joinTiles is an answer as a sentence: tiles in order, a space between each,
// punctuation attached to the word before it, and the first letter
// capitalised. French puts a thin space before "!" and "?", as French
// typesetting does.
func joinTiles(texts []string, locale string) string {
	var b strings.Builder
	for i, t := range texts {
		switch {
		case i == 0:
		case !attaches(t):
			b.WriteByte(' ')
		case locale == "fr" && (t == "!" || t == "?"):
			b.WriteString(" ") // narrow no-break space
		}
		b.WriteString(t)
	}
	return capitalize(b.String())
}

// capitalize raises the first character of s, if it is a letter.
func capitalize(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 || !unicode.IsLower(first) {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
}
