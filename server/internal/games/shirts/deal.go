package shirts

import (
	"math/rand/v2"
	"slices"
)

// card is one drawing or slogan in the pool: just enough to deal it. What the
// card shows lives in the state's drawings and slogans maps, under the same id.
type card struct {
	id     string
	author string
}

// deal hands each player up to `per` cards from pool, at random, and returns
// each player's hand as card ids. It never changes pool or players.
//
// The rules, in the order they give way to each other:
//
//  1. A player never holds the same card twice.
//  2. While the pool has enough, no card goes to two players.
//  3. Nobody is dealt their own work if any arrangement avoids it.
//  4. Everyone gets a full hand while the pool has anything in it: if there
//     are not enough cards to go round, the least-dealt are dealt again.
//
// It works in passes, each one relaxing a rule only for whoever the previous
// pass left short:
//
//   - round robin, one card per player per sweep, other people's cards only;
//   - round robin again, letting players take their own cards;
//   - swaps between hands to get rid of any own card that can be got rid of;
//   - if anyone is still short, deal cards a second time.
//
// Round robin, rather than filling one player's hand at a time, is what keeps
// the last player from finding only their own cards left.
func deal(players []string, pool []card, per int, rng *rand.Rand) map[string][]string {
	hands := make(map[string][]card, len(players))
	if per <= 0 || len(players) == 0 {
		return ids(hands)
	}

	// Shuffled copies, so neither the order cards were made in nor the order
	// players joined decides who gets what. slices.Clone matters: shuffling
	// pool itself would reorder the caller's slice, which Go passes by
	// sharing, not by copying (see the note on clone in state.go).
	deck := slices.Clone(pool)
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	order := slices.Clone(players)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	taken := make([]bool, len(deck)) // by index into deck

	// take hands player p the first untaken card that ok accepts.
	take := func(p string, ok func(card) bool) bool {
		for i, c := range deck {
			if !taken[i] && ok(c) {
				taken[i] = true
				hands[p] = append(hands[p], c)
				return true
			}
		}
		return false
	}
	notOwn := func(p string) func(card) bool {
		return func(c card) bool { return c.author != p }
	}
	anyCard := func(card) bool { return true }

	roundRobin(order, per, hands, func(p string) bool { return take(p, notOwn(p)) })
	roundRobin(order, per, hands, func(p string) bool { return take(p, anyCard) })
	swapOutOwn(order, hands)

	// Anyone still short means the deck ran out. Deal again, starting with the
	// cards dealt fewest times, and other people's before your own.
	dealt := make(map[string]int)
	for _, hand := range hands {
		for _, c := range hand {
			dealt[c.id]++
		}
	}
	reuse := func(p string) bool {
		best := -1
		for i, c := range deck {
			if holds(hands[p], c.id) {
				continue
			}
			if best < 0 || worse(deck[best], c, p, dealt) {
				best = i
			}
		}
		if best < 0 {
			return false // this player already holds every card there is
		}
		c := deck[best]
		dealt[c.id]++
		hands[p] = append(hands[p], c)
		return true
	}
	roundRobin(order, per, hands, reuse)

	return ids(hands)
}

// roundRobin gives each player in order one card per sweep, by calling give,
// until every hand is full or a whole sweep hands nothing out.
func roundRobin(order []string, per int, hands map[string][]card, give func(p string) bool) {
	for {
		progress := false
		for _, p := range order {
			if len(hands[p]) < per && give(p) {
				progress = true
			}
		}
		if !progress {
			return
		}
	}
}

// swapOutOwn trades each card a player was dealt of their own with a card from
// someone else's hand, when the trade leaves neither of them with their own
// work or a duplicate.
func swapOutOwn(order []string, hands map[string][]card) {
	for _, p := range order {
		for i, own := range hands[p] {
			if own.author != p {
				continue
			}
			swapped := false
			for _, q := range order {
				if q == p || swapped {
					continue
				}
				for j, theirs := range hands[q] {
					// own goes to q, who did not make it (p did), so only
					// the card coming back to p needs checking for authorship.
					if theirs.author == p || holds(hands[p], theirs.id) || holds(hands[q], own.id) {
						continue
					}
					hands[p][i], hands[q][j] = theirs, own
					swapped = true
					break
				}
			}
		}
	}
}

// worse reports whether, for player p, card b is a better card to deal again
// than card a: someone else's work before p's own, then the fewer times dealt.
// Ties keep a, which came first in the shuffled deck.
func worse(a, b card, p string, dealt map[string]int) bool {
	aOwn, bOwn := a.author == p, b.author == p
	if aOwn != bOwn {
		return aOwn
	}
	return dealt[b.id] < dealt[a.id]
}

// holds reports whether hand has a card with this id.
func holds(hand []card, id string) bool {
	for _, c := range hand {
		if c.id == id {
			return true
		}
	}
	return false
}

// ids turns each hand into its card ids.
func ids(hands map[string][]card) map[string][]string {
	out := make(map[string][]string, len(hands))
	for p, hand := range hands {
		for _, c := range hand {
			out[p] = append(out[p], c.id)
		}
	}
	return out
}
