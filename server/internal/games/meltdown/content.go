package meltdown

import (
	"math/rand/v2"

	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

// This file holds the shapes of the game's content and how a round picks from
// it. The content itself is in bank.go (questions), scenarios.go (the internet
// posts) and pictures.go (the picture round). None of it is code: adding a
// question, a post or a picture is adding an entry to a list, and
// content_test.go checks every entry is complete.

// The languages the content is written in. The first is the fallback.
var locales = []string{"en", "fr"}

// localized is one piece of player-facing text in every language the game is
// played in. The whole match is played in one language (see
// game.MatchLocale), so a post reads the same on every screen.
type localized struct {
	en string
	fr string
}

// l builds a localized string. Short on purpose: the content files are mostly
// calls to it, and a long name would bury the content.
func l(en, fr string) localized { return localized{en: en, fr: fr} }

// in returns the text in locale, falling back to English.
func (t localized) in(locale string) string {
	if locale == "fr" && t.fr != "" {
		return t.fr
	}
	return t.en
}

// question is one harmless, opinion-based question a player answers before
// anyone knows what their answer will be used for.
type question struct {
	id       string
	category string
	// edgy questions are left out of a family-friendly match.
	edgy bool
	text localized
}

// scenario is one kind of internet post a twister dresses an answer up as.
type scenario struct {
	id          string
	platform    pb.Platform
	site        localized
	kicker      localized
	instruction localized
	placeholder localized
	lead        localized
	maxLength   int
	stars       int          // REVIEW only: the rating shown, 1 to 5
	slot        pb.TwistSlot // where the twist sits on the post; the zero value is above the words
}

// picture is one picture the picture round can offer.
type picture struct {
	id       string
	sky      string
	ground   string
	stickers []sticker
	alt      localized
}

// sticker is one emoji on a picture. See pb.Sticker.
type sticker struct {
	glyph            string
	x, y, size, turn int
	flip             bool
}

// st builds an upright sticker, for the same reason l is short.
func st(glyph string, x, y, size int) sticker {
	return sticker{glyph: glyph, x: x, y: y, size: size}
}

// pickQuestions chooses n different questions for a round: ones not asked yet
// this match if there are enough, and suitable for the match's content filter.
// The bank has far more than a match needs, so a repeat only happens if the
// bank is cut down to almost nothing.
func pickQuestions(bank []question, family bool, used map[string]bool, n int, rng *rand.Rand) []question {
	var fresh, stale []question
	for _, q := range bank {
		if family && q.edgy {
			continue
		}
		if used[q.id] {
			stale = append(stale, q)
		} else {
			fresh = append(fresh, q)
		}
	}
	rng.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
	rng.Shuffle(len(stale), func(i, j int) { stale[i], stale[j] = stale[j], stale[i] })
	pool := append(fresh, stale...)
	out := make([]question, n)
	for i := range out {
		// Modulo only matters for a bank smaller than the table, which
		// content_test.go rules out; it keeps this from ever panicking.
		out[i] = pool[i%len(pool)]
	}
	return out
}

// pickScenarios gives each twister a post to make, in the order given: a
// different one for everyone in the round where the list allows it, and never
// one that twister has already had this match where that is possible.
//
// seen holds "player|scenario" for every pairing so far this match.
func pickScenarios(list []scenario, twisters []string, seen map[string]bool, rng *rand.Rand) map[string]scenario {
	order := make([]scenario, len(list))
	copy(order, list)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	taken := make(map[string]bool)
	out := make(map[string]scenario, len(twisters))
	for _, p := range twisters {
		// Three passes, each looser than the last: new to this player and
		// unused this round; unused this round; anything.
		choose := func(ok func(s scenario) bool) bool {
			for _, s := range order {
				if ok(s) {
					out[p] = s
					taken[s.id] = true
					return true
				}
			}
			return false
		}
		if !choose(func(s scenario) bool { return !taken[s.id] && !seen[p+"|"+s.id] }) &&
			!choose(func(s scenario) bool { return !taken[s.id] }) {
			choose(func(scenario) bool { return true })
		}
	}
	return out
}

// offerPictures deals each player a few different pictures to choose from,
// no picture offered to two players while the catalogue lasts.
func offerPictures(list []picture, players []string, each int, rng *rand.Rand) map[string][]string {
	perm := rng.Perm(len(list))
	out := make(map[string][]string, len(players))
	next := 0
	for _, p := range players {
		ids := make([]string, 0, each)
		for len(ids) < each {
			id := list[perm[next%len(perm)]].id
			next++
			ids = append(ids, id)
		}
		out[p] = ids
	}
	return out
}

// Lookups by id. The lists are short and fixed, so a scan is simplest.

func questionByID(id string) (question, bool) {
	for _, q := range questionBank {
		if q.id == id {
			return q, true
		}
	}
	return question{}, false
}

func scenarioByID(id string) (scenario, bool) {
	for _, s := range scenarioList {
		if s.id == id {
			return s, true
		}
	}
	return scenario{}, false
}

func pictureByID(id string) (picture, bool) {
	for _, p := range pictureList {
		if p.id == id {
			return p, true
		}
	}
	return picture{}, false
}

// textScenarios and photoScenarios split the list by round kind.
func textScenarios() []scenario {
	var out []scenario
	for _, s := range scenarioList {
		if s.platform != pb.Platform_PLATFORM_PHOTO {
			out = append(out, s)
		}
	}
	return out
}

func photoScenarios() []scenario {
	var out []scenario
	for _, s := range scenarioList {
		if s.platform == pb.Platform_PLATFORM_PHOTO {
			out = append(out, s)
		}
	}
	return out
}
