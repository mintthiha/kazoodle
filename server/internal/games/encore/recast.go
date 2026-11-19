package encore

import "math/rand/v2"

// firstNameFormat is the stage name a contestant starts with: just their own
// name.
const firstNameFormat = "{name}"

// recastOf is who a contestant comes back as after being voted out: the same
// player under a new stage name, with a new defining detail and a new look,
// each different from what they had. The pieces come from content.json, so
// the combinations are generated rather than written out one by one.
//
// The stage name is a pattern holding "{name}", which each client fills with
// the player's display name: "Turbo {name}" reads "Turbo Maya". The server
// never handles display names, which belong to the room, not the game.
func recastOf(c contestant, locale string, r *rand.Rand) contestant {
	names := make([]string, len(content.Recast.Names))
	for i, n := range content.Recast.Names {
		names[i] = n.in(locale)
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
		nameFormat: pickOther(names, c.nameFormat, r),
		tag:        pickOther(tags, c.tag, r),
		lookID:     pickOther(looks, c.lookID, r),
		version:    c.version + 1,
	}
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
