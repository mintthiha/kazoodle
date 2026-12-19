package lastcall

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// Every challenge, decided from what its players did. Each row says what was
// handed in and who should be dead.

func TestPoison(t *testing.T) {
	tests := []struct {
		name   string
		poison map[string]int32
		drink  map[string]int32
		dead   []string
		paid   map[string]int32 // poisoner -> money
	}{
		{"one poisoned, one drinks it", map[string]int32{"x": 2}, map[string]int32{"a": 2, "b": 1}, []string{"a"}, map[string]int32{"x": 500}},
		{"nobody finds it", map[string]int32{"x": 2}, map[string]int32{"a": 0, "b": 1}, nil, map[string]int32{"x": 0}},
		{"two poison the same glass, both are paid", map[string]int32{"x": 2, "y": 2}, map[string]int32{"a": 2, "b": 2}, []string{"a", "b"}, map[string]int32{"x": 1000, "y": 1000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_POISON, len(tt.poison), "a", "b")
			for id, g := range tt.poison {
				f.helps[id] = poisonMove(g)
			}
			for id, g := range tt.drink {
				f.moves[id] = drinkMove(g)
			}
			out := f.rules().resolve(f, testRand())
			if got := dead(out); !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
			paid := map[string]int32{}
			for _, p := range out.poisonings {
				paid[p.PlayerId] = p.Money
			}
			if !maps.Equal(paid, tt.paid) {
				t.Errorf("paid %v, want %v", paid, tt.paid)
			}
		})
	}

	t.Run("nobody poisons, so the house does", func(t *testing.T) {
		f := floorOf(pb.Challenge_CHALLENGE_POISON, 0, "a", "b", "c")
		if len(f.steps) != 1 || !f.at(pb.Step_STEP_PLAY) {
			t.Fatalf("steps %v: with nobody safe there is nobody to poison", f.steps)
		}
		out := f.rules().resolve(f, testRand())
		if len(out.poisonings) != 1 || out.poisonings[0].PlayerId != "" {
			t.Errorf("poisonings %v", out.poisonings)
		}
		for _, r := range out.results {
			if !r.Missed || r.Died != (r.Glass == out.poisonings[0].Glass) {
				t.Errorf("%v: not handed a glass and judged by it", r)
			}
		}
	})

	t.Run("poisoners never outnumber the glasses", func(t *testing.T) {
		for others := range maxPlayers {
			if f := floorOf(pb.Challenge_CHALLENGE_POISON, others, "a"); f.glasses <= others {
				t.Errorf("%d glasses for %d poisoners", f.glasses, others)
			}
		}
	})
}

func TestMemory(t *testing.T) {
	// The pattern is whatever was dealt; n right tiles and m wrong ones.
	guess := func(f *floor, n, m int) *pb.FloorMove {
		tiles := slices.Clone(f.lit[:n])
		for i := int32(0); m > 0; i++ {
			if !slices.Contains(f.lit, i) {
				tiles = append(tiles, i)
				m--
			}
		}
		return tilesMove(tiles...)
	}
	tests := []struct {
		name  string
		right map[string][2]int // right and wrong tiles
		dead  []string
	}{
		{"the lowest dies", map[string][2]int{"a": {6, 0}, "b": {4, 1}, "c": {5, 1}}, []string{"b"}},
		{"level at the bottom die together", map[string][2]int{"a": {6, 0}, "b": {3, 1}, "c": {2, 0}}, []string{"b", "c"}},
		{"everyone perfect, nobody dies", map[string][2]int{"a": {6, 0}, "b": {6, 0}, "c": {6, 0}}, nil},
		{"no answer is zero", map[string][2]int{"a": {6, 0}, "b": {1, 0}}, []string{"c"}},
		{"all wrong is zero too, not less", map[string][2]int{"a": {0, 6}, "b": {1, 0}}, []string{"a", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_MEMORY, 1, "a", "b", "c")
			for id, n := range tt.right {
				f.moves[id] = guess(f, n[0], n[1])
			}
			if got := dead(f.rules().resolve(f, testRand())); !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
		})
	}
}

// TestAlone: someone alone on the floor is measured against a target, or the
// only player at risk would always be the lowest.
func TestAlone(t *testing.T) {
	memoryFloor := func(n int) *floor {
		f := floorOf(pb.Challenge_CHALLENGE_MEMORY, 2, "a")
		f.moves["a"] = tilesMove(f.lit[:n]...)
		return f
	}
	sumsFloor := func(n int) *floor {
		f := floorOf(pb.Challenge_CHALLENGE_SUMS, 2, "a")
		f.runs["a"] = sumRun{index: n, correct: n}
		return f
	}
	wordFloor := func(w string) *floor {
		f := floorOf(pb.Challenge_CHALLENGE_SCRAMBLE, 2, "a")
		f.moves["a"] = wordMove(w)
		return f
	}
	tests := []struct {
		name string
		f    *floor
		dies bool
	}{
		{"memory, just enough", memoryFloor(4), false},
		{"memory, one short", memoryFloor(3), true},
		{"sums, just enough", sumsFloor(soloSums), false},
		{"sums, one short", sumsFloor(soloSums - 1), true},
		{"a five-letter word", wordFloor("stone"), false},
		{"a four-letter word", wordFloor("tone"), true},
		{"five letters that are not a word", wordFloor("stoen"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.f.target == 0 {
				t.Fatal("no target")
			}
			if got := len(dead(tt.f.rules().resolve(tt.f, testRand()))) == 1; got != tt.dies {
				t.Errorf("died %v, want %v", got, tt.dies)
			}
		})
	}
}

func TestScramble(t *testing.T) {
	f := floorOf(pb.Challenge_CHALLENGE_SCRAMBLE, 0, "a", "b", "c", "d")
	f.letters = strings.Split("STONEARBIL", "")
	for id, w := range map[string]string{"a": "stone", "b": " Tone ", "c": "brea"} {
		if err := f.rules().play(f, id, wordMove(w), t0); err != nil {
			t.Fatalf("%q: %v", w, err)
		}
	}
	for word, code := range map[string]string{"stones": codeBadLetters, "ston3": codeBadLetters, "  ": codeTextEmpty, "zoo": codeBadLetters} {
		if got := rejectCode(f.rules().play(f, "d", wordMove(word), t0)); got != code {
			t.Errorf("%q: %q, want %q", word, got, code)
		}
	}
	out := f.rules().resolve(f, testRand())
	if got := dead(out); !slices.Equal(got, []string{"c", "d"}) {
		t.Errorf("dead %v: a word that is not one counts the same as none", got)
	}
	if got := moneyOf(out); got["a"] != 500 || got["b"] != 400 || got["c"] != 0 {
		t.Errorf("money %v", got)
	}
	if len(out.bestWord) < 6 {
		t.Errorf("best word %q", out.bestWord)
	}
}

func TestSums(t *testing.T) {
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	three := map[string]sumRun{
		"a": {index: 9, correct: 9, lastRight: at(25)},
		"b": {index: 7, correct: 5, lastRight: at(20)},
		"c": {index: 5, correct: 5, lastRight: at(18)},
	}
	tests := []struct {
		name     string
		runs     map[string]sumRun
		showdown bool
		dead     []string
	}{
		{"level on sums, the slower dies", three, false, []string{"b"}},
		{"level on both die together", map[string]sumRun{"a": {index: 9, correct: 9, lastRight: at(25)}}, false, []string{"b", "c"}},
		{"in the showdown only the best lives", three, true, []string{"b", "c"}},
		{"a dead heat in the showdown goes to the first in line", nil, true, []string{"b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_SUMS, 0, "a", "b", "c")
			f.runs, f.showdown = tt.runs, tt.showdown
			if got := dead(f.rules().resolve(f, testRand())); !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
		})
	}
}

func TestAWrongSumLocksYouOut(t *testing.T) {
	f := floorOf(pb.Challenge_CHALLENGE_SUMS, 0, "a", "b")
	play := func(index, answer int, now time.Time) string {
		return rejectCode(f.rules().play(f, "a", sumMove(index, answer), now))
	}
	if code := play(0, -1, t0); code != "" {
		t.Fatalf("a wrong answer is still an answer: %s", code)
	}
	if code := play(0, f.sums[0].answer, t0); code != codeAlreadyDone {
		t.Errorf("the same sum again: %q", code)
	}
	if code := play(1, f.sums[1].answer, t0.Add(sumLock-time.Millisecond)); code != codeLocked {
		t.Errorf("inside the lock: %q", code)
	}
	if code := play(1, f.sums[1].answer, t0.Add(sumLock)); code != "" {
		t.Errorf("after the lock: %q", code)
	}
	if run := f.runs["a"]; run.correct != 1 || run.index != 2 {
		t.Errorf("run %+v", run)
	}
}

func TestEverySumIsAnswerable(t *testing.T) {
	r := testRand()
	for n := range 2000 {
		s := makeSum(n%sumsDealt, r)
		if len(s.choices) != 4 || !slices.Contains(s.choices, int32(s.answer)) || !slices.IsSorted(s.choices) {
			t.Fatalf("%+v", s)
		}
		if len(slices.Compact(slices.Clone(s.choices))) != 4 || s.choices[0] < 0 {
			t.Fatalf("%+v has a choice twice or below zero", s)
		}
	}
}

func TestBallot(t *testing.T) {
	tests := []struct {
		name   string
		wrote  []string
		votes  map[string]string // voter -> author
		dead   []string
		house  bool
		random bool // one of the writers dies, whichever
	}{
		{name: "the most votes dies", wrote: []string{"a", "b", "c"}, votes: map[string]string{"x": "a", "b": "a", "a": "b"}, dead: []string{"a"}},
		{name: "a tie kills both", wrote: []string{"a", "b", "c"}, votes: map[string]string{"x": "a", "a": "b"}, dead: []string{"a", "b"}},
		{name: "no entry dies too", wrote: []string{"a", "b"}, votes: map[string]string{"x": "a"}, dead: []string{"a", "c"}},
		{name: "the only entry is safe", wrote: []string{"a"}, dead: []string{"b", "c"}},
		{name: "nobody wrote", dead: []string{"a", "b", "c"}},
		{name: "nobody votes, so the house does", wrote: []string{"a", "b", "c"}, house: true, random: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_QUIP, 1, "a", "b", "c")
			for _, id := range tt.wrote {
				if err := f.rules().play(f, id, textMove("by "+id), t0); err != nil {
					t.Fatal(err)
				}
			}
			f.step = 1
			f.openBallot(testRand())
			for voter, author := range tt.votes {
				for _, e := range f.ballot {
					if e.author == author {
						if err := f.rules().play(f, voter, voteMove(e.id), t0); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			out := f.rules().resolve(f, testRand())
			got := dead(out)
			if tt.random {
				if len(got) != 1 {
					t.Errorf("dead %v, want exactly one", got)
				}
			} else if !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
			if out.houseChose != tt.house {
				t.Errorf("houseChose %v", out.houseChose)
			}
		})
	}
}

func TestDrawingsAreChecked(t *testing.T) {
	f := floorOf(pb.Challenge_CHALLENGE_SKETCH, 1, "a", "b")
	many := &pb.Drawing{}
	for range maxStrokes + 1 {
		many.Strokes = append(many.Strokes, &pb.Stroke{Points: []int32{1, 1}})
	}
	tests := []struct {
		name string
		mv   *pb.FloorMove
		code string
	}{
		{"fine", drawMove(0, 0, 1000, 1000), ""},
		{"nothing on it", &pb.FloorMove{Move: &pb.FloorMove_Drawing{Drawing: &pb.Drawing{}}}, codeDrawingEmpty},
		{"half a point", drawMove(1, 2, 3), codeBadMove},
		{"off the paper", drawMove(1, 1001), codeBadMove},
		{"too many points", drawMove(make([]int32, 2*maxPoints+2)...), codeDrawingTooBig},
		{"too many strokes", &pb.FloorMove{Move: &pb.FloorMove_Drawing{Drawing: many}}, codeDrawingTooBig},
		{"not a drawing", textMove("hi"), codeBadMove},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rejectCode(f.rules().play(f, "a", tt.mv, t0)); got != tt.code {
				t.Errorf("got %q, want %q", got, tt.code)
			}
		})
	}
}

func TestGreed(t *testing.T) {
	tests := []struct {
		name  string
		takes map[string]int32
		dead  []string
		money map[string]int32
	}{
		{"the most and the least die, for half", map[string]int32{"a": 2000, "b": 900, "c": 100}, []string{"a", "c"}, map[string]int32{"a": 1000, "b": 900, "c": 50}},
		{"level at the top die together", map[string]int32{"a": 2000, "b": 2000, "c": 100}, []string{"a", "b", "c"}, map[string]int32{"a": 1000, "b": 1000, "c": 50}},
		{"all the same, all dead", map[string]int32{"a": 500, "b": 500, "c": 500}, []string{"a", "b", "c"}, map[string]int32{"a": 250, "b": 250, "c": 250}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_GREED, 0, "a", "b", "c")
			for id, n := range tt.takes {
				if err := f.rules().play(f, id, takeMove(n), t0); err != nil {
					t.Fatal(err)
				}
			}
			out := f.rules().resolve(f, testRand())
			if got := dead(out); !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
			if got := moneyOf(out); !maps.Equal(got, tt.money) {
				t.Errorf("money %v, want %v", got, tt.money)
			}
		})
	}
	f := floorOf(pb.Challenge_CHALLENGE_GREED, 0, "a", "b", "c")
	for _, n := range []int32{0, -100, 150, 2100} {
		if got := rejectCode(f.rules().play(f, "a", takeMove(n), t0)); got != codeBadMove {
			t.Errorf("$%d: %q", n, got)
		}
	}
}

func TestBetray(t *testing.T) {
	tests := []struct {
		name  string
		moves map[string]bool
		dead  []string
		money map[string]int32
	}{
		{"all refuse, all live", map[string]bool{"a": false, "b": false, "c": false}, nil, map[string]int32{"a": 0, "b": 0, "c": 0}},
		{"one takes it, the rest die", map[string]bool{"a": true, "b": false, "c": false}, []string{"b", "c"}, map[string]int32{"a": 3000, "b": 0, "c": 0}},
		{"two share it", map[string]bool{"a": true, "b": true, "c": false}, []string{"c"}, map[string]int32{"a": 1500, "b": 1500, "c": 0}},
		{"all take it, all die", map[string]bool{"a": true, "b": true, "c": true}, []string{"a", "b", "c"}, map[string]int32{"a": 1000, "b": 1000, "c": 1000}},
		{"saying nothing is refusing", map[string]bool{"a": true, "b": true}, []string{"c"}, map[string]int32{"a": 1500, "b": 1500, "c": 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := floorOf(pb.Challenge_CHALLENGE_BETRAY, 0, "a", "b", "c")
			for id, took := range tt.moves {
				f.moves[id] = betrayMove(took)
			}
			out := f.rules().resolve(f, testRand())
			if got := dead(out); !slices.Equal(got, tt.dead) {
				t.Errorf("dead %v, want %v", got, tt.dead)
			}
			if got := moneyOf(out); !maps.Equal(got, tt.money) {
				t.Errorf("money %v, want %v", got, tt.money)
			}
		})
	}
}

func TestPickChallenge(t *testing.T) {
	for risk := 1; risk <= maxPlayers; risk++ {
		for others := 0; others+risk <= maxPlayers; others++ {
			var played []pb.Challenge
			r := testRand()
			for range 20 {
				c := pickChallenge(nil, played, risk, others, r)
				if !challenges[c].fits(risk, others) {
					t.Fatalf("%s does not fit %d at risk, %d others", c, risk, others)
				}
				if len(played) > 0 && played[len(played)-1] == c {
					t.Fatalf("%s twice running", c)
				}
				played = append(played, c)
			}
		}
	}
	// A host who turned everything off still gets a game.
	var all []pb.Challenge
	for c := range challenges {
		all = append(all, c)
	}
	pickChallenge(all, nil, 1, 2, testRand())
	// And one who left a single challenge on gets only that.
	only := slices.DeleteFunc(slices.Clone(all), func(c pb.Challenge) bool { return c == pb.Challenge_CHALLENGE_SUMS })
	if c := pickChallenge(only, []pb.Challenge{pb.Challenge_CHALLENGE_SUMS}, 3, 2, testRand()); c != pb.Challenge_CHALLENGE_SUMS {
		t.Errorf("picked %s, which is turned off", c)
	}
}
