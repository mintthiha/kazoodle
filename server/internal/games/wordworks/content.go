package wordworks

import (
	// Imported only for its side effect: it makes the //go:embed comment
	// below work. The underscore says "nothing from it is used by name".
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// The prompts and word banks are data, not code: content.json, next to this
// file. Adding a prompt means editing that file and nothing else.
//
// The comment below is a compiler directive. At build time Go reads
// content.json into contentJSON, so the file travels inside the binary.
//
//go:embed content.json
var contentJSON []byte

// locales are the languages the content is written in. The first is the
// fallback for a player who reads neither.
var locales = []string{"en", "fr"}

// The prompt categories, as content.json names them.
const (
	catWarmup    = "warmup"
	catInterview = "interview"
	catOffice    = "office"
	catPitch     = "pitch"
)

// roundCategories is what each round's answer prompts are about, in order.
var roundCategories = [rounds]string{catInterview, catOffice, catPitch}

// wireCategory is a category as the protocol names it.
func wireCategory(cat string) pb.Category {
	switch cat {
	case catInterview:
		return pb.Category_CATEGORY_INTERVIEW
	case catOffice:
		return pb.Category_CATEGORY_OFFICE
	case catPitch:
		return pb.Category_CATEGORY_PITCH
	default:
		return pb.Category_CATEGORY_UNSPECIFIED
	}
}

// prompt is one question in both languages. The `json:"en"` after each field
// is a struct tag: it tells encoding/json which key fills the field. Fields
// must be exported (capitalised) for encoding/json to see them.
type prompt struct {
	EN string `json:"en"`
	FR string `json:"fr"`
	// Edgy prompts are left out of a family-friendly match.
	Edgy bool `json:"edgy"`
}

// in is the prompt in a locale.
func (p prompt) in(locale string) string {
	if locale == "fr" {
		return p.FR
	}
	return p.EN
}

// wordList is a list of words in each language.
type wordList struct {
	EN []string `json:"en"`
	FR []string `json:"fr"`
}

func (w wordList) in(locale string) []string {
	if locale == "fr" {
		return w.FR
	}
	return w.EN
}

// catalogue is everything in content.json.
type catalogue struct {
	Prompts map[string][]prompt `json:"prompts"`
	// House words fill a pool the warm-ups left short. They belong to nobody.
	House wordList `json:"house"`
	// Helpers are the small words and punctuation every pool gets.
	Helpers wordList `json:"helpers"`
	// Blocked words are dropped from warm-up answers in a family match.
	Blocked wordList `json:"blocked"`
}

// content is the catalogue every match plays from. It is read once, when the
// program starts, and never changed after, so every room can read it at once
// without a lock.
var content = mustLoad(contentJSON)

// mustLoad parses and checks the catalogue, and panics if it is unusable. The
// file is compiled in, so a broken one is a mistake by whoever edited it, not
// something a player did: crashing at startup (and in the tests) beats a
// server that fails mid-match.
func mustLoad(data []byte) catalogue {
	c, err := load(data)
	if err != nil {
		panic(fmt.Sprintf("wordworks: content.json: %v", err))
	}
	return c
}

// load parses and checks a catalogue.
func load(data []byte) (catalogue, error) {
	var c catalogue
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("parsing: %w", err)
	}
	// Enough family-safe prompts that a full match never has to repeat one:
	// two warm-ups for each of ten players in a round, and three answer
	// prompts a round.
	need := map[string]int{
		catWarmup:    warmupsEach * maxPlayers,
		catInterview: 3,
		catOffice:    3,
		catPitch:     3,
	}
	for cat, n := range need {
		safe := 0
		for i, p := range c.Prompts[cat] {
			if strings.TrimSpace(p.EN) == "" || strings.TrimSpace(p.FR) == "" {
				return c, fmt.Errorf("%s prompt %d is missing a language", cat, i)
			}
			if !p.Edgy {
				safe++
			}
		}
		if safe < n {
			return c, fmt.Errorf("%s has %d family-friendly prompts, needs %d", cat, safe, n)
		}
	}
	for _, loc := range locales {
		if n := len(c.House.in(loc)); n < defaultPoolSize {
			return c, fmt.Errorf("%d house words in %s, needs %d", n, loc, defaultPoolSize)
		}
		if len(c.Helpers.in(loc)) == 0 {
			return c, fmt.Errorf("no helper words in %s", loc)
		}
		for _, w := range c.Blocked.in(loc) {
			if w != strings.ToLower(w) {
				return c, fmt.Errorf("blocked word %q in %s must be lower case", w, loc)
			}
		}
	}
	return c, nil
}

// promptID names one prompt: its category and its place in content.json.
func promptID(cat string, i int) string {
	return fmt.Sprintf("%s/%d", cat, i)
}

// promptByID looks a prompt up by the id promptID gave it.
func promptByID(id string) (prompt, bool) {
	cat, rest, ok := strings.Cut(id, "/")
	if !ok {
		return prompt{}, false
	}
	var i int
	if _, err := fmt.Sscanf(rest, "%d", &i); err != nil {
		return prompt{}, false
	}
	list := content.Prompts[cat]
	if i < 0 || i >= len(list) {
		return prompt{}, false
	}
	return list[i], true
}

// promptText is a prompt in a locale, or "" for an id that names none.
func promptText(id, locale string) string {
	p, _ := promptByID(id)
	return p.in(locale)
}

// pickPrompts chooses n prompts from a category: ones not asked yet this
// match first, in a random order. A family match never gets an edgy one. Only
// when every fresh prompt is used up (a long match, or many restarts) does it
// reuse asked ones, and only when there are fewer prompts than n at all does
// one id appear twice in the result.
//
// It does not mark anything as asked; the caller does, once it has used them.
func pickPrompts(cat string, n int, family bool, asked map[string]bool, rng *rand.Rand) []string {
	var fresh, used []string
	for i, p := range content.Prompts[cat] {
		if family && p.Edgy {
			continue
		}
		id := promptID(cat, i)
		if asked[id] {
			used = append(used, id)
		} else {
			fresh = append(fresh, id)
		}
	}
	shuffle(rng, fresh)
	shuffle(rng, used)
	pool := append(fresh, used...)

	out := make([]string, n)
	for i := range out {
		out[i] = pool[i%len(pool)]
	}
	return out
}

// shuffle puts ids in a random order, in place.
func shuffle[T any](rng *rand.Rand, xs []T) {
	rng.Shuffle(len(xs), func(i, j int) { xs[i], xs[j] = xs[j], xs[i] })
}
