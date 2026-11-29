package encore

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"
)

// vowels are the letters a recast may change, in lower case. Plain vowels
// only: an accented letter (é, ô) is left alone, because swapping it for a
// plain one reads as a typo rather than as a new name.
const vowels = "aeiou"

// recastOf is who a contestant comes back as after being voted out: the same
// player under a new stage name, with a new defining detail and a new look,
// each different from what they had. The stage name they leave behind goes
// on the end of their history.
//
// base is the name the player joined with, for the fallback variations.
// taken is every name the new one must not match: the other contestants'
// stage names and everyone's joined names. The contestant's own earlier
// names are avoided too, so a second recast never flips back to the first.
func recastOf(c contestant, base string, taken []string, locale string, r *rand.Rand) contestant {
	// slices.Concat builds a new slice, so neither taken nor c.previous (both
	// possibly shared with another state) is written into.
	avoid := slices.Concat(taken, c.previous, []string{c.name})
	name, ok := swapVowel(c.name, avoid, r)
	if !ok {
		name = variation(base, avoid, locale, r)
	}

	tags := make([]string, len(content.Recast.Tags))
	for i, t := range content.Recast.Tags {
		tags[i] = t.in(locale)
	}
	looks := make([]string, len(content.Looks))
	for i, l := range content.Looks {
		looks[i] = l.ID
	}
	return contestant{
		name:     name,
		previous: slices.Concat(c.previous, []string{c.name}),
		tag:      pickOther(tags, c.tag, r),
		lookID:   pickOther(looks, c.lookID, r),
		version:  c.version + 1,
	}
}

// swapVowel changes one vowel in name to another ("Maya" to "Moya"), keeping
// its case. Of every such change it picks one at random that matches no name
// in avoid. It reports false when there is none: no vowel to change, or
// every change clashes.
func swapVowel(name string, avoid []string, r *rand.Rand) (string, bool) {
	// Work in runes, not bytes, so a name with an accent or an emoji in it is
	// indexed by character. Go strings are UTF-8 bytes; name[i] would be a
	// byte, and changing one could split a character in half.
	runes := []rune(name)

	type swap struct {
		at int
		to rune
	}
	var options []swap
	for i, ch := range runes {
		lower := unicode.ToLower(ch)
		if !strings.ContainsRune(vowels, lower) {
			continue
		}
		for _, v := range vowels {
			if v == lower {
				continue
			}
			if unicode.IsUpper(ch) {
				v = unicode.ToUpper(v)
			}
			options = append(options, swap{at: i, to: v})
		}
	}
	r.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })

	for _, o := range options {
		out := slices.Clone(runes)
		out[o.at] = o.to
		if candidate := string(out); !nameTaken(candidate, avoid) {
			return candidate, true
		}
	}
	return "", false
}

// variation is the fallback for a name swapVowel cannot change: a pattern
// from content.json ("Turbo {name}", "{name} 2.0") around the player's own
// name, or failing every one of those, the name with a number after it.
func variation(base string, avoid []string, locale string, r *rand.Rand) string {
	patterns := make([]string, len(content.Recast.Names))
	for i, n := range content.Recast.Names {
		patterns[i] = n.in(locale)
	}
	r.Shuffle(len(patterns), func(i, j int) { patterns[i], patterns[j] = patterns[j], patterns[i] })
	for _, p := range patterns {
		if n := strings.ReplaceAll(p, "{name}", base); !nameTaken(n, avoid) {
			return n
		}
	}
	// avoid is finite, so some number is free and this loop ends.
	for i := 2; ; i++ {
		if n := fmt.Sprintf("%s %d", base, i); !nameTaken(n, avoid) {
			return n
		}
	}
}

// nameTaken reports whether name matches any in avoid, ignoring case:
// "MOYA" and "Moya" read as the same contestant on a TV.
func nameTaken(name string, avoid []string) bool {
	for _, a := range avoid {
		if strings.EqualFold(name, a) {
			return true
		}
	}
	return false
}

// pickOther draws one of options that is not current. options must hold at
// least two different values, which content.go checks at startup.
func pickOther(options []string, current string, r *rand.Rand) string {
	var pool []string
	for _, o := range options {
		if o != current {
			pool = append(pool, o)
		}
	}
	return pool[r.IntN(len(pool))]
}
