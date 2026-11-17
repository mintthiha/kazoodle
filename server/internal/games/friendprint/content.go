package friendprint

import (
	// Imported only for its side effect: it is what makes the //go:embed
	// comment below work. The underscore says "I use nothing from it by name".
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

// The themes and roles are data, not code: themes.json, next to this file.
// Adding a theme means editing that file and nothing else.
//
// The comment below is a compiler directive, not a remark. At build time Go
// reads themes.json and puts its bytes in themesJSON, so the file travels
// inside the server binary and there is nothing to find on disk at run time.
//
//go:embed themes.json
var themesJSON []byte

// locales are the languages the content is written in. The first is the
// fallback for a player who reads neither.
var locales = []string{"en", "fr"}

// The `json:"..."` after each field below is a struct tag: a string attached
// to the field that encoding/json reads to learn which JSON key fills it.
// Fields must be exported (capitalised) for encoding/json to see them at all,
// which is why these are, in otherwise unexported types.

// words is one role in one language: what it is called, and the pieces it
// lends to a player's final title.
type words struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Adjective and Vibe describe; Noun is what the title-holder is. In
	// French, Adjective is a complement ("du bon chemin") and Vibe a trailing
	// phrase ("en roue libre"), so neither ever has to agree with the noun.
	Adjective string `json:"adjective"`
	Noun      string `json:"noun"`
	Vibe      string `json:"vibe"`
}

type role struct {
	ID string `json:"id"`
	EN words  `json:"en"`
	FR words  `json:"fr"`
}

// in is the role's words in a locale.
func (r role) in(locale string) words {
	if locale == "fr" {
		return r.FR
	}
	return r.EN
}

// label is a name and a line about it, in one language.
type label struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type theme struct {
	ID    string `json:"id"`
	EN    label  `json:"en"`
	FR    label  `json:"fr"`
	Roles []role `json:"roles"`
}

func (t theme) in(locale string) label {
	if locale == "fr" {
		return t.FR
	}
	return t.EN
}

// roleByID finds one of the theme's roles.
func (t theme) roleByID(id string) (role, bool) {
	for _, r := range t.Roles {
		if r.ID == id {
			return r, true
		}
	}
	return role{}, false
}

// text is one string in each language.
type text struct {
	EN string `json:"en"`
	FR string `json:"fr"`
}

func (t text) in(locale string) string {
	if locale == "fr" {
		return t.FR
	}
	return t.EN
}

// catalogue is everything in themes.json.
type catalogue struct {
	Themes []theme `json:"themes"`
	// FallbackTitles are for a player who earned no role at all.
	FallbackTitles []text `json:"fallbackTitles"`
}

// content is the catalogue every match plays from. It is read once, when the
// program starts, and never changed after, so every room can read it at once
// without a lock.
var content = mustLoad(themesJSON)

// mustLoad parses and checks the catalogue, and panics if it is unusable.
//
// A panic is right here and almost nowhere else in this package: the file is
// compiled into the binary, so a broken one is a mistake by whoever edited
// it, not something a player did. Crashing at startup (and in the tests)
// beats starting a server that fails mid-match.
func mustLoad(data []byte) catalogue {
	c, err := load(data)
	if err != nil {
		panic(fmt.Sprintf("friendprint: themes.json: %v", err))
	}
	return c
}

// load parses the catalogue and checks it can serve the biggest match.
func load(data []byte) (catalogue, error) {
	var c catalogue
	if err := json.Unmarshal(data, &c); err != nil {
		return catalogue{}, fmt.Errorf("parsing: %w", err)
	}
	if err := c.check(); err != nil {
		return catalogue{}, err
	}
	return c, nil
}

// check reports the first thing wrong with the catalogue: too little of it
// for a full table and a full-length match, a repeated id, or a missing
// string in either language.
func (c catalogue) check() error {
	// Every round offers themesOffered themes nobody has played yet, and
	// each round uses up one.
	if need := maxRounds + themesOffered - 1; len(c.Themes) < need {
		return fmt.Errorf("%d themes, need at least %d", len(c.Themes), need)
	}
	if len(c.FallbackTitles) < maxPlayers {
		return fmt.Errorf("%d fallback titles, need %d so no two players share one", len(c.FallbackTitles), maxPlayers)
	}
	for i, t := range c.FallbackTitles {
		if t.EN == "" || t.FR == "" {
			return fmt.Errorf("fallback title %d is missing a language", i)
		}
	}

	themeIDs := make(map[string]bool)
	for _, t := range c.Themes {
		if t.ID == "" || themeIDs[t.ID] {
			return fmt.Errorf("theme id %q is empty or repeated", t.ID)
		}
		themeIDs[t.ID] = true
		for _, l := range []label{t.EN, t.FR} {
			if l.Name == "" || l.Description == "" {
				return fmt.Errorf("theme %s is missing a name or description", t.ID)
			}
		}
		if len(t.Roles) < maxPlayers {
			return fmt.Errorf("theme %s has %d roles, need %d (one per player)", t.ID, len(t.Roles), maxPlayers)
		}
		roleIDs := make(map[string]bool)
		for _, r := range t.Roles {
			if r.ID == "" || roleIDs[r.ID] {
				return fmt.Errorf("theme %s: role id %q is empty or repeated", t.ID, r.ID)
			}
			roleIDs[r.ID] = true
			for _, w := range []words{r.EN, r.FR} {
				if w.Name == "" || w.Description == "" || w.Adjective == "" || w.Noun == "" || w.Vibe == "" {
					return fmt.Errorf("theme %s: role %s is missing a string", t.ID, r.ID)
				}
			}
		}
	}
	return nil
}

// themeByID finds a theme in the catalogue.
func themeByID(id string) (theme, bool) {
	for _, t := range content.Themes {
		if t.ID == id {
			return t, true
		}
	}
	return theme{}, false
}

// offerThemes picks n themes to vote between: ones not played yet this match,
// in a random order. Only when those run out does it reach for played ones.
func offerThemes(themes []theme, used map[string]bool, n int, rng *rand.Rand) []string {
	var fresh, played []string
	for _, t := range themes {
		if used[t.ID] {
			played = append(played, t.ID)
		} else {
			fresh = append(fresh, t.ID)
		}
	}
	rng.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
	rng.Shuffle(len(played), func(i, j int) { played[i], played[j] = played[j], played[i] })
	// fresh first, so played themes are only reached once fresh runs out.
	pool := append(fresh, played...)
	return pool[:min(n, len(pool))]
}

// pickRoles picks n of a theme's roles, in a random order: exactly one role
// per player, whatever the size of the table.
func pickRoles(t theme, n int, rng *rand.Rand) []string {
	ids := make([]string, len(t.Roles))
	for i, r := range t.Roles {
		ids[i] = r.ID
	}
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return ids[:min(n, len(ids))]
}
