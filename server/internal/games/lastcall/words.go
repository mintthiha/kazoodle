package lastcall

import (
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// The dictionaries: sorted, lowercase, plain a to z, 3 to 8 letters. Where they
// come from and their licence are in words/README.md.

//go:embed words/en.txt
var wordsEN string

//go:embed words/fr.txt
var wordsFR string

// dictionary is a sorted list of words. The words are slices of the one
// embedded string (a Go string is a pointer and a length, and cutting one up
// copies nothing), so this costs 16 bytes a word on top of the file itself.
type dictionary []string

// strings.Fields splits on any whitespace, so a file Git checked out with
// Windows line endings reads the same.
var dictionaries = map[string]dictionary{
	"en": strings.Fields(wordsEN),
	"fr": strings.Fields(wordsFR),
}

func dictionaryFor(locale string) dictionary {
	if d, ok := dictionaries[locale]; ok {
		return d
	}
	return dictionaries["en"]
}

// has reports whether a normalised word is in the dictionary. The list is
// sorted, so a binary search finds it in about 17 steps.
func (d dictionary) has(word string) bool {
	_, ok := slices.BinarySearch(d, word)
	return ok
}

// longest is the longest word that can be made from these letters, the first
// alphabetically if several tie, or "".
func (d dictionary) longest(letters []string) string {
	have := countLetters(strings.ToLower(strings.Join(letters, "")))
	best := ""
	for _, w := range d {
		if len(w) > len(best) && fits(w, have) {
			best = w
		}
	}
	return best
}

// tally counts each letter a to z. An array, not a slice: its size is part of
// its type, and assigning it copies all 26 counts.
type tally [26]int

func countLetters(w string) tally {
	var t tally
	for _, r := range w {
		if r >= 'a' && r <= 'z' {
			t[r-'a']++
		}
	}
	return t
}

// fits reports whether word uses no letter more often than have holds it.
func fits(word string, have tally) bool {
	need := countLetters(word)
	for i := range need {
		if need[i] > have[i] {
			return false
		}
	}
	return true
}

// normalise is a typed word as the dictionary spells it: lowercase, accents
// folded away, œ and æ opened up.
func normalise(w string) string {
	w = strings.ToLower(strings.TrimSpace(w))
	w = strings.NewReplacer("œ", "oe", "æ", "ae").Replace(w)
	// NFD splits é into e and a separate accent mark; dropping every mark
	// (Unicode class Mn) leaves the bare letter.
	strip := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)))
	out, _, err := transform.String(strip, w)
	if err != nil {
		return w // not valid text, so no dictionary word either
	}
	return out
}

// The letters of the pool, each as often as it is worth drawing: a bag of
// tiles. Kept free of letters that only make a pool worse (J, Q, W, X).
const (
	vowelBag     = "aaaaeeeeeeiiiiooouu"
	consonantBag = "bbccddddffgghhkllllmmmnnnnnpppprrrrrsssssttttttvvyz"

	poolLetters = 10
	poolVowels  = 4
	// goodWord is how long a word a pool has to allow. A pool with nothing
	// longer than four letters in it is no test of anything.
	goodWord = 6
)

// dealLetters draws a pool with at least one word of goodWord letters in it.
// A handful of tries nearly always does it; the last try is used as it is, so
// this cannot loop forever.
func dealLetters(d dictionary, r *rand.Rand) []string {
	var pool []string
	for range 20 {
		pool = pool[:0]
		for i := range poolLetters {
			bag := consonantBag
			if i < poolVowels {
				bag = vowelBag
			}
			pool = append(pool, strings.ToUpper(string(bag[r.IntN(len(bag))])))
		}
		if len(d.longest(pool)) >= goodWord {
			break
		}
	}
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool
}
