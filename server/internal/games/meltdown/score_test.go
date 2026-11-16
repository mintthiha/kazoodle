package meltdown

import (
	"reflect"
	"testing"
)

// Three posts in a round: A's answer twisted by B, B's by C, C's by A.
func threePosts() []entry {
	return []entry{
		{author: "A", twister: "B", post: "X", twist: "x"},
		{author: "B", twister: "C", post: "Y", twist: "y"},
		{author: "C", twister: "A", post: "Z", twist: "z"},
	}
}

// votesFor builds a ballot box: n voters for each letter, with made-up voter
// ids (scoreRound only counts).
func votesFor(counts map[string]int) map[string]string {
	out := make(map[string]string)
	i := 0
	for letter, n := range counts {
		for range n {
			i++
			out[string(rune('a'+i))] = letter
		}
	}
	return out
}

func TestScoreRound(t *testing.T) {
	tests := []struct {
		name   string
		votes  map[string]int
		mult   int
		points map[string]int
		best   []string // letters that are a Best Burn
	}{
		{
			// The spec's example: five votes for B's twist of A's answer.
			// B gets 500 and A 100, plus the Best Burn's 150 and 30. B also
			// wrote the answer behind Y, which got one vote: 20 more. C made
			// Y: 100.
			name:   "the spec's example",
			votes:  map[string]int{"X": 5, "Y": 1},
			mult:   1,
			points: map[string]int{"A": 100 + 30, "B": 500 + 150 + 20, "C": 100},
			best:   []string{"X"},
		},
		{
			name:   "a tie for the most votes makes both a Best Burn",
			votes:  map[string]int{"X": 2, "Y": 2, "Z": 1},
			mult:   1,
			points: map[string]int{"A": 40 + 30 + 100, "B": 200 + 150 + 40 + 30, "C": 200 + 150 + 20},
			best:   []string{"X", "Y"},
		},
		{
			name:   "no votes, no points and no Best Burn",
			votes:  map[string]int{},
			mult:   1,
			points: map[string]int{"A": 0, "B": 0, "C": 0},
		},
		{
			name:   "the last round counts double, bonus included",
			votes:  map[string]int{"Z": 1},
			mult:   2,
			points: map[string]int{"A": (100 + 150) * 2, "B": 0, "C": (20 + 30) * 2},
			best:   []string{"Z"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scored, points := scoreRound(threePosts(), votesFor(tt.votes), tt.mult)
			if !reflect.DeepEqual(points, tt.points) {
				t.Errorf("points = %v, want %v", points, tt.points)
			}
			var best []string
			for _, p := range scored {
				if p.votes != tt.votes[p.post] {
					t.Errorf("%s has %d votes, want %d", p.post, p.votes, tt.votes[p.post])
				}
				if p.best {
					best = append(best, p.post)
				}
			}
			if !reflect.DeepEqual(best, tt.best) {
				t.Errorf("best burns = %v, want %v", best, tt.best)
			}
		})
	}
}

func TestRankPlayers(t *testing.T) {
	ledger := []map[string]int{
		{"p1": 100, "p2": 300, "p3": 100, "p4": 0},
		{"p1": 200, "p2": 0, "p3": 0, "p4": 50},
	}
	rows := rankPlayers([]string{"p1", "p2", "p3", "p4"}, ledger)
	want := []standing{
		// p1 and p2 tie on 300 and share first; join order puts p1 above.
		{id: "p1", score: 300, delta: 200, rank: 1, rounds: []int{100, 200}},
		{id: "p2", score: 300, delta: 0, rank: 1, rounds: []int{300, 0}},
		{id: "p3", score: 100, delta: 0, rank: 3, rounds: []int{100, 0}},
		{id: "p4", score: 50, delta: 50, rank: 4, rounds: []int{0, 50}},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rankPlayers =\n%+v\nwant\n%+v", rows, want)
	}
	if got := winners(rows); !reflect.DeepEqual(got, []string{"p1", "p2"}) {
		t.Errorf("winners = %v, want both tied leaders", got)
	}
}

func TestNobodyScoredMeansNoWinner(t *testing.T) {
	rows := rankPlayers([]string{"p1", "p2", "p3"}, []map[string]int{{}})
	for _, r := range rows {
		if r.rank != 1 {
			t.Errorf("%s ranked %d on a zero-zero-zero table", r.id, r.rank)
		}
	}
	if got := winners(rows); got != nil {
		t.Errorf("winners = %v, want none", got)
	}
}

func TestGallery(t *testing.T) {
	history := []entry{
		{author: "a", twist: "1", votes: 2, twisterPoints: 200},
		{author: "b", twist: "2", votes: 0},
		{author: "c", twist: "", votes: 0}, // never became a post
		{author: "d", twist: "4", votes: 3, twisterPoints: 450},
		{author: "e", twist: "5", votes: 2, twisterPoints: 700}, // doubled round
		{author: "f", twist: "6", votes: 2, twisterPoints: 200},
	}
	var got []string
	for _, e := range gallery(history, 3) {
		got = append(got, e.author)
	}
	// Most votes first; on equal votes the doubled post; then the earlier.
	if want := []string{"d", "e", "a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("gallery = %v, want %v", got, want)
	}
}
