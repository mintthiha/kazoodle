package meltdown

import "math/rand/v2"

// handOut decides who twists whose answer this round. It returns
// author -> twister, and the hand-out is a derangement: every author's answer
// goes to exactly one other player, every player gets exactly one answer, and
// nobody gets their own.
//
// Among the hand-outs it tries, it keeps the one that repeats the fewest
// pairings from earlier rounds (pairs counts "author>twister"), so the same
// two people are not stuck together all match. With three players there are
// only two possible hand-outs, so repeats are unavoidable there; with more
// there is usually one with no repeats at all.
//
// It is pure: the same authors, pairs and rng always give the same result.
// Fewer than two authors cannot be handed out, and get an empty map.
func handOut(authors []string, pairs map[string]int, rng *rand.Rand) map[string]string {
	n := len(authors)
	if n < 2 {
		return map[string]string{}
	}

	// cost of a permutation: how many of its pairings have happened before.
	// perm[i] is the index of the player who twists authors[i].
	cost := func(perm []int) int {
		c := 0
		for i, j := range perm {
			c += pairs[pairKey(authors[i], authors[j])]
		}
		return c
	}

	// Try random shuffles, keeping the cheapest that is a derangement, and
	// stop at the first that repeats nothing. A shuffle is a derangement
	// about a third of the time, so a couple of hundred tries find plenty.
	var best []int
	bestCost := 0
	const tries = 200
	for t := 0; t < tries; t++ {
		perm := rng.Perm(n)
		if !isDerangement(perm) {
			continue
		}
		if c := cost(perm); best == nil || c < bestCost {
			best, bestCost = perm, c
		}
		if bestCost == 0 {
			break
		}
	}
	if best == nil {
		// Only reachable by astronomically bad luck, but a rotation (everyone
		// passes to the next seat) is always a derangement, so there is
		// always an answer.
		best = make([]int, n)
		for i := range best {
			best[i] = (i + 1) % n
		}
	}

	out := make(map[string]string, n)
	for i, j := range best {
		out[authors[i]] = authors[j]
	}
	return out
}

// isDerangement reports whether no element of perm stays in its own place.
func isDerangement(perm []int) bool {
	for i, j := range perm {
		if i == j {
			return false
		}
	}
	return true
}

// pairKey is the key handOut's pairs map counts by.
func pairKey(author, twister string) string {
	return author + ">" + twister
}
