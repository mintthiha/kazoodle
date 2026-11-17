package friendprint

import "strings"

// This file builds the title each player is given at the end: a phrase put
// together from the roles they actually earned. It is deterministic on
// purpose (no AI call, no randomness), so the same match always ends with
// the same titles and the game never depends on anything outside itself.

// titleFor combines the words of the roles a player earned, in the order
// they earned them, into one title:
//
//   - the noun comes from the latest role, since that is who they ended up as;
//   - the adjective comes from the first role, so two roles give a title
//     neither had alone;
//   - with three roles or more, a vibe from one in between goes on as well.
//
// With a single role, the adjective and noun are both its own. earned must
// not be empty: a player with no roles gets a fallback title instead, never
// words from roles they did not earn.
//
// English reads "The <vibe> <adjective> <noun>". French puts the noun first
// and its pieces are written as complements ("Boussole à grignotines en roue
// libre"), so nothing has to agree in gender with anything.
func titleFor(earned []words, locale string) string {
	noun := earned[len(earned)-1].Noun
	adjective := earned[0].Adjective
	vibe := ""
	if len(earned) >= 3 {
		vibe = earned[len(earned)/2].Vibe
	}

	// Leave out a piece that only repeats one already in the title: "The
	// Lost Lost Wanderer" is not a title.
	if strings.EqualFold(adjective, noun) {
		adjective = ""
	}
	if strings.EqualFold(vibe, adjective) || strings.EqualFold(vibe, noun) {
		vibe = ""
	}

	var parts []string
	if locale == "fr" {
		parts = []string{noun, adjective, vibe}
	} else {
		parts = []string{"The", vibe, adjective, noun}
	}
	// Join the pieces that are not empty with single spaces.
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}
