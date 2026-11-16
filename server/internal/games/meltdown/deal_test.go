package meltdown

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func ids(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i+1)
	}
	return out
}

func seeded(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 0)) }

// TestHandOutIsADerangement checks the spec's three rules at every table
// size, across many seeds: nobody gets their own answer, every answer goes to
// exactly one player, and every player gets exactly one.
func TestHandOutIsADerangement(t *testing.T) {
	for n := 2; n <= maxPlayers; n++ {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			authors := ids(n)
			for seed := uint64(1); seed <= 50; seed++ {
				deal := handOut(authors, map[string]int{}, seeded(seed))
				if len(deal) != n {
					t.Fatalf("seed %d: %d answers handed out, want %d", seed, len(deal), n)
				}
				got := make(map[string]int)
				for author, twister := range deal {
					if author == twister {
						t.Fatalf("seed %d: %s got their own answer", seed, author)
					}
					got[twister]++
				}
				for _, p := range authors {
					if got[p] != 1 {
						t.Fatalf("seed %d: %s was handed %d answers", seed, p, got[p])
					}
				}
			}
		})
	}
}

func TestHandOutIsRandom(t *testing.T) {
	seen := make(map[string]bool)
	authors := ids(5)
	for seed := uint64(1); seed <= 30; seed++ {
		deal := handOut(authors, map[string]int{}, seeded(seed))
		var b strings.Builder
		for _, a := range authors {
			b.WriteString(deal[a])
		}
		seen[b.String()] = true
	}
	if len(seen) < 5 {
		t.Errorf("30 seeds gave only %d different hand-outs", len(seen))
	}
}

func TestHandOutNeedsTwo(t *testing.T) {
	for _, authors := range [][]string{nil, {"p1"}} {
		if deal := handOut(authors, map[string]int{}, seeded(1)); len(deal) != 0 {
			t.Errorf("%v: handed out %v", authors, deal)
		}
	}
}

// TestHandOutAvoidsRepeatPartners plays two rounds back to back: the second
// must not repeat any pairing from the first when a hand-out exists that
// doesn't. At three players there is exactly one: the other direction round
// the table. At four there is always at least one.
func TestHandOutAvoidsRepeatPartners(t *testing.T) {
	for _, n := range []int{3, 4, 5} {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			authors := ids(n)
			for seed := uint64(1); seed <= 30; seed++ {
				pairs := make(map[string]int)
				for a, tw := range handOut(authors, pairs, seeded(seed)) {
					pairs[pairKey(a, tw)]++
				}
				for a, tw := range handOut(authors, pairs, seeded(seed+1000)) {
					if pairs[pairKey(a, tw)] > 0 {
						t.Fatalf("seed %d: %s handed to %s again", seed, a, tw)
					}
				}
			}
		})
	}
}
