package lastcall

import (
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// The Escape: the one player with a body and every ghost race down a corridor
// for the only exit. Each turn shows a category and some options; every option
// judged rightly (picked if it belongs, left if it does not) is one space
// forward. This file is the race's rules as plain functions on a race, with no
// messages and no clock.

const (
	trackLength = 20 // spaces from the far end to the exit

	// Where everyone starts, in spaces from the exit: the living player, the
	// richest ghost, the next one, and the rest.
	startBody        = 14
	startFirstGhost  = 17
	startSecondGhost = 18
	startOtherGhosts = trackLength

	// escapeOptions is how many options a turn shows. Ghosts judge all of
	// them, the living player only the first bodyOptions: that is what pays
	// for the head start.
	escapeOptions = 3
	bodyOptions   = 2

	// startDark is where the dark waits: just behind the last starting place.
	startDark = trackLength + 1

	// maxTurns is the most a race can last: by then the dark has reached the
	// exit itself (see darkStep, and TestDarkAlwaysEndsTheRace).
	maxTurns = 10
)

// darkStep is how far the dark moves at the end of a turn. It sleeps through
// the first two, then speeds up.
func darkStep(turn int) int {
	switch {
	case turn <= 2:
		return 0
	case turn <= 5:
		return 2
	case turn <= 8:
		return 3
	default:
		return 4
	}
}

// race is the Escape as it stands.
type race struct {
	turn    int // from 1; 0 before the first
	runners map[string]runner
	body    string // who has the body
	dark    int    // spaces from the exit

	category escapeCategory
	options  []option
	picks    map[string][]int32 // player -> the options they said belong; values are only ever replaced
	// last is what happened at the end of the latest turn.
	last turnResult
}

// runner is one player's place in the corridor.
type runner struct {
	distance int // from the exit; 0 or less is out
	caught   bool
}

// option is one thing that does or does not belong to the turn's category.
type option struct {
	text    text
	belongs bool
}

// turnResult is everything one turn did.
type turnResult struct {
	moves         []turnMove
	thief, victim string   // a body changed hands, or both ""
	caught        []string // by the dark, this turn
}

type turnMove struct {
	player    string
	submitted bool
	selected  []int32
	gained    int
	perfect   bool
}

// clone copies the maps a handler writes into.
func (r *race) clone() *race {
	c := *r
	c.runners = maps.Clone(r.runners)
	c.picks = maps.Clone(r.picks)
	return &c
}

// optionsFor is how many of the turn's options a player judges.
func (r *race) optionsFor(id string) int {
	if id == r.body {
		return bodyOptions
	}
	return escapeOptions
}

// running reports whether a player is still in the race.
func (r *race) running(id string) bool {
	x, ok := r.runners[id]
	return ok && !x.caught
}

// startRace puts everyone still here on the track. ghosts is in leaderboard
// order, so the richest start closest.
func startRace(body string, ghosts []string) *race {
	r := &race{
		runners: map[string]runner{body: {distance: startBody}},
		body:    body,
		dark:    startDark,
		picks:   make(map[string][]int32),
	}
	for i, id := range ghosts {
		at := startOtherGhosts
		switch i {
		case 0:
			at = startFirstGhost
		case 1:
			at = startSecondGhost
		}
		r.runners[id] = runner{distance: at}
	}
	return r
}

// dealOptions chooses a turn's options. Each is a coin toss between something
// that belongs and something that does not, so none, some or all of them can.
func dealOptions(c escapeCategory, rng *rand.Rand) []option {
	in, out := rng.Perm(len(c.In)), rng.Perm(len(c.Out))
	opts := make([]option, escapeOptions)
	for i := range opts {
		if rng.IntN(2) == 0 {
			opts[i] = option{text: c.In[in[i]], belongs: true}
		} else {
			opts[i] = option{text: c.Out[out[i]]}
		}
	}
	return opts
}

// judge is how many of the first n options a selection got right: picked and
// belongs, or not picked and does not.
func judge(opts []option, n int, selected []int32) int {
	right := 0
	for i := range n {
		if slices.Contains(selected, int32(i)) == opts[i].belongs {
			right++
		}
	}
	return right
}

// playTurn ends a turn: everyone moves, a ghost who caught the living player
// takes their body, and the dark comes on. order is every player still here in
// a fixed order, and ahead is the leaderboard's tie-break.
//
// Whoever has the body is always the furthest along once this is done (any
// ghost level with or past them has just become them), which is why reaching
// the exit and having the body come to the same thing.
func (r *race) playTurn(order []string, ahead func(a, b string) bool) {
	res := turnResult{}
	gained := make(map[string]int)
	for _, id := range order {
		if !r.running(id) {
			continue
		}
		m := turnMove{player: id}
		n := r.optionsFor(id)
		// Someone who sent nothing has judged nothing, so they stay put. An
		// empty selection that was sent is an answer: none of them belong.
		if sel, ok := r.picks[id]; ok {
			m.submitted, m.selected = true, sel
			m.gained = judge(r.options, n, sel)
			m.perfect = m.gained == n
		}
		gained[id] = m.gained
		x := r.runners[id]
		x.distance -= m.gained
		r.runners[id] = x
		res.moves = append(res.moves, m)
	}

	// A ghost level with the body or past it takes it. They must have moved
	// this turn, or two players side by side would swap it for ever. Among
	// several, the furthest along takes it, then the leaderboard decides.
	thief := ""
	for _, id := range order {
		if id == r.body || !r.running(id) || gained[id] == 0 || r.runners[id].distance > r.runners[r.body].distance {
			continue
		}
		if thief == "" || r.closer(id, thief, ahead) {
			thief = id
		}
	}
	if thief != "" {
		res.thief, res.victim = thief, r.body
		r.body = thief
	}

	// The exit comes before the dark: someone through the door is safe.
	if r.runners[r.body].distance > 0 {
		r.dark -= darkStep(r.turn)
		for _, id := range order {
			if x := r.runners[id]; r.running(id) && x.distance >= r.dark {
				x.caught = true
				r.runners[id] = x
				res.caught = append(res.caught, id)
			}
		}
	}
	r.last = res
}

// closer reports whether a is nearer the exit than b, with the leaderboard as
// the tie-break.
func (r *race) closer(a, b string, ahead func(a, b string) bool) bool {
	x, y := r.runners[a].distance, r.runners[b].distance
	if x != y {
		return x < y
	}
	return ahead(a, b)
}

// verdict is who has won, if anyone has: whoever got out, or, once the dark
// has left one runner or none, whoever got the furthest. Level with a ghost,
// the player with the body wins: a ghost who drew level on the doorstep has
// just taken it, and that is what walks out of the door.
func (r *race) verdict(order []string, ahead func(a, b string) bool) (winner string, ending pb.Ending) {
	best, left := r.body, 0
	for _, id := range order {
		if r.running(id) {
			left++
		}
		switch {
		case best == "":
			best = id
		case best == r.body:
			if r.runners[id].distance < r.runners[best].distance {
				best = id
			}
		case r.closer(id, best, ahead):
			best = id
		}
	}
	switch {
	case best == "":
		return "", pb.Ending_ENDING_UNSPECIFIED
	case r.runners[best].distance <= 0:
		return best, pb.Ending_ENDING_ESCAPED
	case left <= 1:
		return best, pb.Ending_ENDING_DARK
	default:
		return "", pb.Ending_ENDING_UNSPECIFIED
	}
}

// leave takes a player off the track. If they had the body, the ghost
// furthest along gets it.
func (r *race) leave(id string, order []string, ahead func(a, b string) bool) {
	delete(r.runners, id)
	delete(r.picks, id)
	if r.body != id {
		return
	}
	r.body = ""
	for _, other := range order {
		if r.running(other) && (r.body == "" || r.closer(other, r.body, ahead)) {
			r.body = other
		}
	}
}
