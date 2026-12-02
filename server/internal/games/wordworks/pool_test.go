package wordworks

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

func TestCutWordsTracksWhoWroteEachTile(t *testing.T) {
	words := cutWords([]response{
		{player: "p1", index: 0, text: "Big red bus"},
		{player: "p2", index: 1, text: "tiny shit boat"},
	}, false, "en")
	if len(words) != 6 {
		t.Fatalf("%d tiles, want 6", len(words))
	}
	first, last := words[0], words[5]
	if first.id != "w1" || first.text != "big" || first.source != "p1" || first.response != "p1#0" || first.kind != pb.TileKind_TILE_KIND_WORD {
		t.Errorf("first tile %+v", first)
	}
	if last.id != "w6" || last.source != "p2" || last.response != "p2#1" {
		t.Errorf("last tile %+v", last)
	}
}

func TestAFamilyMatchDropsBlockedWords(t *testing.T) {
	words := cutWords([]response{{player: "p1", text: "tiny Shit boat"}}, true, "en")
	var got []string
	for _, w := range words {
		got = append(got, w.text)
	}
	if !slices.Equal(got, []string{"tiny", "boat"}) {
		t.Errorf("got %q", got)
	}
}

// sixEach is warm-up words for each player: p1 wrote "p1-0".."p1-5", etc.
func sixEach(players ...string) []tile {
	var rs []response
	for _, p := range players {
		var ws []string
		for i := range 6 {
			ws = append(ws, fmt.Sprintf("%s-%d", p, i))
		}
		rs = append(rs, response{player: p, text: strings.Join(ws, " ")})
	}
	return cutWords(rs, false, "en")
}

// sourcesIn counts a pool's tiles by who wrote them ("house" for nobody).
func sourcesIn(pool []string, all []tile) map[string]int {
	byID := make(map[string]tile)
	for _, w := range all {
		byID[w.id] = w
	}
	bySource := make(map[string]int)
	for _, id := range pool {
		src := byID[id].source
		if src == "" {
			src = "house"
		}
		bySource[src]++
	}
	return bySource
}

func TestDealPools(t *testing.T) {
	everyone := []string{"p1", "p2", "p3", "p4"}
	tests := []struct {
		name    string
		writers []string
		size    int
		floor   int
		// what p1's pool holds, by whose words
		want map[string]int
	}{
		{
			name:    "plenty: other players only, spread evenly",
			writers: everyone,
			size:    12, floor: 6,
			want: map[string]int{"p2": 4, "p3": 4, "p4": 4},
		},
		{
			name:    "short: all the others' words, then your own back",
			writers: everyone,
			size:    20, floor: 10,
			want: map[string]int{"p1": 2, "p2": 6, "p3": 6, "p4": 6},
		},
		{
			name:    "nobody wrote: house words up to the floor",
			writers: nil,
			size:    24, floor: 12,
			want: map[string]int{"house": 12},
		},
		{
			name:    "only p1 wrote: their own words, then house words",
			writers: []string{"p1"},
			size:    24, floor: 12,
			want: map[string]int{"house": 6, "p1": 6},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			words := sixEach(tt.writers...)
			pools, house := dealPools(words, everyone, tt.size, tt.floor, "en", rand.New(rand.NewPCG(1, 2)))
			all := append(slices.Clone(words), house...)
			// fmt prints a map's keys sorted, so the strings compare.
			if got := sourcesIn(pools["p1"], all); fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("p1's pool by writer = %v, want %v", got, tt.want)
			}
			for p, pool := range pools {
				if len(pool) > tt.size {
					t.Errorf("%s was dealt %d tiles, more than %d", p, len(pool), tt.size)
				}
				seen := make(map[string]bool)
				for _, id := range pool {
					if seen[id] {
						t.Errorf("%s holds %s twice", p, id)
					}
					seen[id] = true
				}
			}
		})
	}
}

func TestDealingIsReproducible(t *testing.T) {
	words := sixEach("p1", "p2", "p3")
	deal := func() map[string][]string {
		pools, _ := dealPools(words, []string{"p1", "p2", "p3"}, 10, 5, "en", rand.New(rand.NewPCG(9, 9)))
		return pools
	}
	if fmt.Sprint(deal()) != fmt.Sprint(deal()) {
		t.Error("the same seed dealt differently")
	}
}

func TestHelperTilesBelongToNobody(t *testing.T) {
	for _, h := range helperTiles("fr") {
		if h.kind != pb.TileKind_TILE_KIND_HELPER || h.source != "" || !strings.HasPrefix(h.id, "c") {
			t.Errorf("helper %+v", h)
		}
	}
}
