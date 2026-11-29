package encore

import (
	// Imported only for its side effect: it makes the //go:embed comment
	// below work. The underscore says "nothing from it is used by name".
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// The prompts, the casting details, the looks and the pieces a recast is
// built from are data, not code: content.json, next to this file. Adding a
// prompt means editing that file and nothing else.
//
// The comment below is a compiler directive. At build time Go reads
// content.json into contentJSON, so the file travels inside the binary.
//
//go:embed content.json
var contentJSON []byte

// locales are the languages the content is written in. The first is the
// fallback for a player who reads neither.
var locales = []string{"en", "fr"}

// text is one string in each language. The `json:"en"` after each field is a
// struct tag: it tells encoding/json which key fills the field. Fields must be
// exported (capitalised) for encoding/json to see them.
type text struct {
	EN string `json:"en"`
	FR string `json:"fr"`
}

// in is the text in a locale.
func (t text) in(locale string) string {
	if locale == "fr" {
		return t.FR
	}
	return t.EN
}

// look is one cosmetic: an emoji, known by a stable id.
type look struct {
	ID    string `json:"id"`
	Emoji string `json:"emoji"`
}

// catalogue is everything in content.json.
type catalogue struct {
	// Prompts are keyed by the challenge's key in season ("premiere", ...).
	Prompts map[string][]text `json:"prompts"`
	Tags    []text            `json:"tags"`
	Looks   []look            `json:"looks"`
	Recast  struct {
		// Names are stage-name patterns, each holding "{name}". A recast
		// changes a vowel in the name; these are the fallback for a name
		// with no vowel to change (see recast.go).
		Names []text `json:"names"`
		Tags  []text `json:"tags"`
	} `json:"recast"`
}

// content is the catalogue every season plays from. It is read once, when
// the program starts, and never changed after, so every room can read it at
// once without a lock.
var content = mustLoad(contentJSON)

// mustLoad parses and checks the catalogue, and panics if it is unusable.
// The file is compiled in, so a broken one is a mistake by whoever edited it,
// not something a player did: crashing at startup (and in the tests) beats a
// server that fails mid-season.
func mustLoad(data []byte) catalogue {
	c, err := load(data)
	if err != nil {
		panic(fmt.Sprintf("encore: content.json: %v", err))
	}
	return c
}

// load parses and checks a catalogue.
func load(data []byte) (catalogue, error) {
	var c catalogue
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("parsing: %w", err)
	}
	for _, ch := range season {
		prompts := c.Prompts[ch.key]
		if len(prompts) == 0 {
			return c, fmt.Errorf("no %s prompts", ch.key)
		}
		for i, p := range prompts {
			if err := complete(p); err != nil {
				return c, fmt.Errorf("%s prompt %d: %w", ch.key, i, err)
			}
			// A connections prompt is about the writer's partner, and the
			// client fills the partner in.
			if ch.kind == season[1].kind && (!strings.Contains(p.EN, "{partner}") || !strings.Contains(p.FR, "{partner}")) {
				return c, fmt.Errorf("%s prompt %d does not name {partner} in both languages", ch.key, i)
			}
		}
	}
	if len(c.Tags) < tagsOffered {
		return c, fmt.Errorf("%d casting details, need at least %d", len(c.Tags), tagsOffered)
	}
	for i, t := range c.Tags {
		if err := complete(t); err != nil {
			return c, fmt.Errorf("casting detail %d: %w", i, err)
		}
	}
	if len(c.Looks) < 2 {
		return c, fmt.Errorf("%d looks, need at least 2 so a recast can change it", len(c.Looks))
	}
	seen := make(map[string]bool)
	for _, l := range c.Looks {
		if l.ID == "" || l.Emoji == "" || seen[l.ID] {
			return c, fmt.Errorf("look %q is blank or repeated", l.ID)
		}
		seen[l.ID] = true
	}
	if len(c.Recast.Names) < 2 || len(c.Recast.Tags) < 2 {
		return c, fmt.Errorf("a recast needs at least 2 names and 2 details to choose from")
	}
	for i, n := range c.Recast.Names {
		if err := complete(n); err != nil {
			return c, fmt.Errorf("recast name %d: %w", i, err)
		}
		if !strings.Contains(n.EN, "{name}") || !strings.Contains(n.FR, "{name}") {
			return c, fmt.Errorf("recast name %d does not hold {name} in both languages", i)
		}
	}
	for i, t := range c.Recast.Tags {
		if err := complete(t); err != nil {
			return c, fmt.Errorf("recast detail %d: %w", i, err)
		}
	}
	return c, nil
}

// complete returns an error unless t is written in every language.
func complete(t text) error {
	if strings.TrimSpace(t.EN) == "" || strings.TrimSpace(t.FR) == "" {
		return fmt.Errorf("missing a language: %+v", t)
	}
	return nil
}

// lookByID finds a look.
func lookByID(id string) (look, bool) {
	for _, l := range content.Looks {
		if l.ID == id {
			return l, true
		}
	}
	return look{}, false
}
