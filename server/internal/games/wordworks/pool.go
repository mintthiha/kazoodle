package wordworks

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// This file is the word pool: cutting the round's warm-up answers into tiles
// that remember who wrote them, and dealing each player a pool of tiles. It
// is pure: it takes the round's answers and a random source and returns
// values, so it is tested without a match around it.

// response is one warm-up answer.
type response struct {
	player string
	index  int // which of the player's icebreakers, 0-based
	text   string
}

// responseID names one warm-up answer: "p3#1" is p3's second.
func responseID(player string, index int) string {
	return fmt.Sprintf("%s#%d", player, index)
}

// cutWords cuts the round's warm-up answers into word tiles, numbered "w1",
// "w2"... in the order given, so the same answers always give the same ids. A
// family match drops blocked words.
func cutWords(responses []response, family bool, locale string) []tile {
	var out []tile
	for _, r := range responses {
		for _, word := range tokenize(r.text) {
			if family && isBlocked(word, locale) {
				continue
			}
			out = append(out, tile{
				id:       fmt.Sprintf("w%d", len(out)+1),
				text:     word,
				kind:     pb.TileKind_TILE_KIND_WORD,
				source:   r.player,
				response: responseID(r.player, r.index),
			})
		}
	}
	return out
}

// houseTile is house word i as a tile. Its id is fixed by its place in the
// bank, so two players dealt the same house word hold the same tile.
func houseTile(i int, locale string) tile {
	return tile{id: fmt.Sprintf("h%d", i+1), text: content.House.in(locale)[i], kind: pb.TileKind_TILE_KIND_HOUSE}
}

// helperTiles are the helper words every player gets, when they are on.
func helperTiles(locale string) []tile {
	words := content.Helpers.in(locale)
	out := make([]tile, len(words))
	for i, w := range words {
		out[i] = tile{id: fmt.Sprintf("c%d", i+1), text: w, kind: pb.TileKind_TILE_KIND_HELPER}
	}
	return out
}

// dealPools gives every player a pool of tile ids, at most size of them.
//
// A pool is other players' words first, dealt round-robin: one word from each
// other player in turn, so every contributor is in every pool and nobody's
// long answers crowd the rest out. Only when the others' words run out does a
// player get their own back, and only when even that leaves the pool below
// floor are house words added. The pool is then shuffled, so its order does
// not give the round-robin away.
//
// It returns the pools and the house tiles it dealt, so the caller can add
// those to the round's tiles.
func dealPools(words []tile, players []string, size, floor int, locale string, rng *rand.Rand) (map[string][]string, []tile) {
	// Group the words by who wrote them, keeping the order writers first
	// appear in, so the result does not depend on Go's map order.
	var sources []string
	bySource := make(map[string][]tile)
	for _, w := range words {
		if _, seen := bySource[w.source]; !seen {
			sources = append(sources, w.source)
		}
		bySource[w.source] = append(bySource[w.source], w)
	}

	pools := make(map[string][]string, len(players))
	houseUsed := make(map[int]bool)
	houseCount := len(content.House.in(locale))
	for _, p := range players {
		var groups [][]tile
		for _, src := range sources {
			if src == p {
				continue
			}
			// A copy, since each player's deal shuffles and consumes it.
			g := slices.Clone(bySource[src])
			shuffle(rng, g)
			groups = append(groups, g)
		}
		shuffle(rng, groups)

		var pool []string
		for len(pool) < size {
			took := false
			for i := range groups {
				if len(pool) == size {
					break
				}
				if len(groups[i]) > 0 {
					pool = append(pool, groups[i][0].id)
					groups[i] = groups[i][1:]
					took = true
				}
			}
			if !took {
				break // every other player's words are dealt
			}
		}

		own := slices.Clone(bySource[p])
		shuffle(rng, own)
		for _, w := range own {
			if len(pool) == size {
				break
			}
			pool = append(pool, w.id)
		}

		if len(pool) < floor {
			for _, i := range rng.Perm(houseCount) {
				if len(pool) >= floor {
					break
				}
				pool = append(pool, houseTile(i, locale).id)
				houseUsed[i] = true
			}
		}

		shuffle(rng, pool)
		pools[p] = pool
	}

	var house []tile
	for i := range houseCount {
		if houseUsed[i] {
			house = append(house, houseTile(i, locale))
		}
	}
	return pools, house
}

// sampleTexts is up to n of the round's word texts in a random order, for the
// main screen's pool beat. No owners: it is only the words.
func sampleTexts(words []tile, n int, rng *rand.Rand) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.text
	}
	shuffle(rng, out)
	if len(out) > n {
		out = out[:n]
	}
	return out
}
