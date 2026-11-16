package shirts

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// pool builds a pool where author i made counts[i] cards. Card ids say who
// made them, which makes a failing test readable.
func makePool(counts ...int) ([]string, []card) {
	var players []string
	var out []card
	for i, n := range counts {
		p := fmt.Sprintf("p%d", i+1)
		players = append(players, p)
		for j := 0; j < n; j++ {
			out = append(out, card{id: fmt.Sprintf("%s-%d", p, j), author: p})
		}
	}
	return players, out
}

// checkHands fails t if any hand breaks a rule that always holds: the right
// size, no card twice in one hand, only cards from the pool.
func checkHands(t *testing.T, players []string, pool []card, per int, hands map[string][]string) {
	t.Helper()
	inPool := make(map[string]bool)
	for _, c := range pool {
		inPool[c.id] = true
	}
	want := min(per, len(pool))
	for _, p := range players {
		hand := hands[p]
		if len(hand) != want {
			t.Errorf("%s got %d cards, want %d", p, len(hand), want)
		}
		seen := make(map[string]bool)
		for _, id := range hand {
			if !inPool[id] {
				t.Errorf("%s got %q, which is not in the pool", p, id)
			}
			if seen[id] {
				t.Errorf("%s got %q twice", p, id)
			}
			seen[id] = true
		}
	}
}

func authorOf(pool []card, id string) string {
	for _, c := range pool {
		if c.id == id {
			return c.author
		}
	}
	return ""
}

func ownCards(pool []card, hands map[string][]string) int {
	n := 0
	for p, hand := range hands {
		for _, id := range hand {
			if authorOf(pool, id) == p {
				n++
			}
		}
	}
	return n
}

func timesDealt(hands map[string][]string) map[string]int {
	out := make(map[string]int)
	for _, hand := range hands {
		for _, id := range hand {
			out[id]++
		}
	}
	return out
}

func TestDeal(t *testing.T) {
	tests := []struct {
		name   string
		counts []int // cards each player made
		per    int
		// wantOwn is how many own cards are unavoidable; -1 skips the check.
		wantOwn int
		// unique: no card may go to two players.
		unique bool
	}{
		{"round 1 drawings, 3 players", []int{3, 3, 3}, 2, 0, true},
		{"round 1 drawings, 8 players", []int{3, 3, 3, 3, 3, 3, 3, 3}, 2, 0, true},
		{"round 1 drawings, 12 players", []int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3}, 2, 0, true},
		{"slogans, every card dealt, 3 players", []int{4, 4, 4}, 4, 0, true},
		{"slogans, every card dealt, 12 players", []int{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4}, 4, 0, true},
		{"one player wrote more than the rest", []int{8, 4, 4}, 4, 0, true},
		{"one player drew nothing", []int{3, 3, 0}, 2, 0, true},
		{"one player drew everything", []int{6, 0, 0}, 2, 2, true},
		{"too few to go round reuses cards", []int{1, 1, 1}, 2, -1, false},
		{"a single card for everyone", []int{1, 0, 0}, 2, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Many seeds, because a deal that only works for some shuffles is
			// the bug this is looking for.
			for seed := uint64(0); seed < 200; seed++ {
				players, pool := makePool(tt.counts...)
				hands := deal(players, pool, tt.per, rand.New(rand.NewPCG(seed, 1)))
				checkHands(t, players, pool, tt.per, hands)
				if tt.wantOwn >= 0 {
					if got := ownCards(pool, hands); got != tt.wantOwn {
						t.Fatalf("seed %d: %d own cards dealt, want %d: %v", seed, got, tt.wantOwn, hands)
					}
				}
				if tt.unique {
					for id, n := range timesDealt(hands) {
						if n > 1 {
							t.Fatalf("seed %d: %s dealt %d times with enough to go round", seed, id, n)
						}
					}
				}
			}
		})
	}
}

func TestDealSpreadsReusedCardsEvenly(t *testing.T) {
	// Three cards, three players wanting two each: six deals of three cards,
	// so each card should go out exactly twice.
	players, pool := makePool(1, 1, 1)
	for seed := uint64(0); seed < 100; seed++ {
		hands := deal(players, pool, 2, rand.New(rand.NewPCG(seed, 1)))
		for id, n := range timesDealt(hands) {
			if n != 2 {
				t.Fatalf("seed %d: %s dealt %d times, want 2: %v", seed, id, n, hands)
			}
		}
	}
}

func TestDealEdgeCases(t *testing.T) {
	players, _ := makePool(0, 0, 0)
	if hands := deal(players, nil, 2, rand.New(rand.NewPCG(1, 1))); len(hands) != 0 {
		t.Errorf("an empty pool dealt %v", hands)
	}
	_, pool := makePool(2, 2)
	if hands := deal(nil, pool, 2, rand.New(rand.NewPCG(1, 1))); len(hands) != 0 {
		t.Errorf("no players got %v", hands)
	}
}

func TestDealDoesNotChangeItsInputs(t *testing.T) {
	players, pool := makePool(3, 3, 3)
	before := fmt.Sprint(players, pool)
	deal(players, pool, 2, rand.New(rand.NewPCG(9, 9)))
	if after := fmt.Sprint(players, pool); after != before {
		t.Errorf("deal reordered its inputs:\n%s\n%s", before, after)
	}
}
