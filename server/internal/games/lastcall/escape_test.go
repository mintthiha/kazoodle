package lastcall

import (
	"slices"
	"testing"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// byName breaks ties alphabetically, standing in for the leaderboard.
func byName(a, b string) bool { return a < b }

// track is a race with "a" alive and everyone at the distances given. Every
// option belongs, so a player who selects the first n moves n spaces.
func track(turn, dark int, at map[string]int) (*race, []string) {
	r := &race{turn: turn, body: "a", dark: dark, runners: map[string]runner{}, picks: map[string][]int32{}}
	for range escapeOptions {
		r.options = append(r.options, option{belongs: true})
	}
	for id, d := range at {
		r.runners[id] = runner{distance: d}
	}
	return r, sortedKeys(at)
}

// moves has a player select their first n options.
func (r *race) moves(id string, n int) {
	sel := []int32{}
	for i := range n {
		sel = append(sel, int32(i))
	}
	r.picks[id] = sel
}

func TestJudge(t *testing.T) {
	opts := []option{{belongs: true}, {belongs: false}, {belongs: true}}
	tests := []struct {
		name     string
		n        int
		selected []int32
		want     int
	}{
		{"all right", 3, []int32{0, 2}, 3},
		{"leaving one that does not belong counts", 3, nil, 1},
		{"all wrong", 3, []int32{1}, 0},
		{"the living player only judges two", 2, []int32{0}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judge(opts, tt.n, tt.selected); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPlayTurn(t *testing.T) {
	type d = map[string]int
	tests := []struct {
		name   string
		turn   int
		dark   int
		at     d
		moves  d
		body   string
		caught []string
		winner string
		ending pb.Ending
	}{
		{name: "nobody moves, nothing changes", turn: 1, dark: 21, at: d{"a": 14, "b": 17}, body: "a"},
		{name: "a ghost draws level and takes the body", turn: 1, dark: 21, at: d{"a": 14, "b": 16}, moves: d{"b": 2}, body: "b"},
		{name: "a ghost who stood still does not", turn: 1, dark: 21, at: d{"a": 14, "b": 14}, body: "a"},
		{name: "a moving player keeps ahead", turn: 1, dark: 21, at: d{"a": 14, "b": 16}, moves: d{"a": 2, "b": 2}, body: "a"},
		{name: "of two, the furthest along takes it", turn: 1, dark: 21, at: d{"a": 14, "b": 16, "c": 15}, moves: d{"b": 3, "c": 3}, body: "c"},
		{name: "level, the leaderboard decides", turn: 1, dark: 21, at: d{"a": 14, "b": 15, "c": 15}, moves: d{"b": 3, "c": 3}, body: "b"},
		{name: "the dark takes several", turn: 3, dark: 12, at: d{"a": 5, "b": 10, "c": 11, "e": 9}, body: "a", caught: []string{"b", "c"}},
		{name: "the dark takes all but one", turn: 3, dark: 12, at: d{"a": 5, "b": 10, "c": 11}, body: "a", caught: []string{"b", "c"}, winner: "a", ending: pb.Ending_ENDING_DARK},
		{name: "the dark takes everyone, the furthest wins", turn: 9, dark: 6, at: d{"a": 2, "b": 4}, body: "a", caught: []string{"a", "b"}, winner: "a", ending: pb.Ending_ENDING_DARK},
		{name: "the living player gets out", turn: 4, dark: 15, at: d{"a": 2, "b": 5}, moves: d{"a": 2}, body: "a", winner: "a", ending: pb.Ending_ENDING_ESCAPED},
		{name: "a ghost passes them at the door", turn: 4, dark: 15, at: d{"a": 1, "b": 2}, moves: d{"a": 1, "b": 3}, body: "b", winner: "b", ending: pb.Ending_ENDING_ESCAPED},
		{name: "both out level, the thief has the body", turn: 4, dark: 15, at: d{"a": 1, "b": 2}, moves: d{"a": 1, "b": 2}, body: "b", winner: "b", ending: pb.Ending_ENDING_ESCAPED},
		{name: "out the door before the dark gets there", turn: 9, dark: 3, at: d{"a": 2, "b": 5}, moves: d{"a": 2}, body: "a", winner: "a", ending: pb.Ending_ENDING_ESCAPED},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, order := track(tt.turn, tt.dark, tt.at)
			for id, n := range tt.moves {
				r.moves(id, n)
			}
			r.playTurn(order, byName)
			if r.body != tt.body {
				t.Errorf("%s has the body, want %s", r.body, tt.body)
			}
			if !slices.Equal(r.last.caught, tt.caught) {
				t.Errorf("caught %v, want %v", r.last.caught, tt.caught)
			}
			winner, ending := r.verdict(order, byName)
			if winner != tt.winner || ending != tt.ending {
				t.Errorf("winner %q by %s, want %q by %s", winner, ending, tt.winner, tt.ending)
			}
		})
	}
}

// TestDarkAlwaysEndsTheRace is the proof behind maxTurns: if nobody ever
// moves, or everybody is always half right, a race still ends in time.
func TestDarkAlwaysEndsTheRace(t *testing.T) {
	dark := startDark
	for turn := 1; turn <= maxTurns; turn++ {
		dark -= darkStep(turn)
	}
	if dark > 1 {
		t.Errorf("after %d turns the dark is still %d from the exit", maxTurns, dark)
	}
}

func TestStartRace(t *testing.T) {
	r := startRace("a", []string{"b", "c", "d", "e"})
	want := map[string]int{"a": startBody, "b": 17, "c": 18, "d": 20, "e": 20}
	for id, d := range want {
		if r.runners[id].distance != d {
			t.Errorf("%s starts at %d, want %d", id, r.runners[id].distance, d)
		}
	}
	if r.optionsFor("a") != 2 || r.optionsFor("b") != 3 {
		t.Error("the living player judges two options and a ghost three")
	}
}

func TestLeavingTheRaceHandsTheBodyOn(t *testing.T) {
	r, _ := track(1, 21, map[string]int{"a": 10, "b": 15, "c": 12, "d": 11})
	x := r.runners["d"]
	x.caught = true
	r.runners["d"] = x
	r.leave("a", []string{"b", "c", "d"}, byName)
	if r.body != "c" {
		t.Errorf("%q has the body, want c: the furthest along the dark has not taken", r.body)
	}
}
