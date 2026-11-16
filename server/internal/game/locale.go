package game

import "strings"

// MatchLocale picks the one language a whole match is played in, for a game
// whose content is written in several: the most common among the players, and
// on a tie whichever of the tied languages the earliest player to join reads.
//
// One language for everyone is what makes a word game work: two answers can
// only be compared, and a post only read aloud, if they are in the same
// language.
//
// have lists the languages the game's content is written in, as "en", "fr".
// The first is the fallback for a player whose language is not among them.
// players must not be empty.
func MatchLocale(players []Player, have []string) string {
	counts := make(map[string]int)
	for _, p := range players {
		counts[supportedLocale(p.Locale, have)]++
	}
	best := supportedLocale(players[0].Locale, have)
	for _, p := range players {
		// Strictly more, so a tie keeps the language seen first.
		if loc := supportedLocale(p.Locale, have); counts[loc] > counts[best] {
			best = loc
		}
	}
	return best
}

// supportedLocale maps a player's locale ("fr-CA", "en") onto one in have,
// defaulting to have's first.
func supportedLocale(locale string, have []string) string {
	lower := strings.ToLower(locale)
	for _, l := range have {
		if strings.HasPrefix(lower, l) {
			return l
		}
	}
	return have[0]
}
