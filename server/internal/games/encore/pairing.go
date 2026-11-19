package encore

import (
	"math/rand/v2"
	"slices"
)

// pairUp is the connections round's matchmaking. It shuffles the players and
// pairs them off in that order, each writing about the other. With an odd
// number, the last three form a trio that writes round in a circle (A about
// B, B about C, C about A), so nobody is left without a prompt and nobody is
// written about twice.
//
// It returns writer → partner and the writers in the order their answers
// should be shown, which keeps each pair's answers side by side.
func pairUp(players []string, r *rand.Rand) (map[string]string, []string) {
	order := slices.Clone(players)
	r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	pairs := make(map[string]string, len(order))
	i := 0
	for ; len(order)-i >= 2; i += 2 {
		if len(order)-i == 3 {
			break // the last three make a trio, below
		}
		a, b := order[i], order[i+1]
		pairs[a] = b
		pairs[b] = a
	}
	if rest := order[i:]; len(rest) == 3 {
		pairs[rest[0]] = rest[1]
		pairs[rest[1]] = rest[2]
		pairs[rest[2]] = rest[0]
	}
	return pairs, order
}
