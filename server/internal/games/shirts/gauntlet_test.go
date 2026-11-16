package shirts

import "testing"

func TestShowdownSettle(t *testing.T) {
	tests := []struct {
		name             string
		rematch          bool
		champ, chal      int
		want             outcome
		wantChampion     string
		wantNext         int
		wantRematchAfter bool
	}{
		{"champion wins", false, 3, 1, outcome{winner: "a", loser: "b", streak: 2}, "a", 2, false},
		{"challenger wins", false, 1, 3, outcome{winner: "b", loser: "a", streak: 1}, "b", 2, false},
		{"a tie calls a rematch", false, 2, 2, outcome{tied: true}, "a", 1, true},
		{"nobody voting is a tie", false, 0, 0, outcome{tied: true}, "a", 1, true},
		{"a rematch tie keeps the champion", true, 2, 2, outcome{winner: "a", loser: "b", kept: true, streak: 2}, "a", 2, false},
		{"a rematch can be won outright", true, 1, 2, outcome{winner: "b", loser: "a", streak: 1}, "b", 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newShowdown([]string{"a", "b", "c"})
			s.streak = 1 // "a" has already won one
			s.rematch = tt.rematch
			next, got := s.settle(tt.champ, tt.chal)
			if got != tt.want {
				t.Errorf("outcome %+v, want %+v", got, tt.want)
			}
			if next.champion != tt.wantChampion || next.next != tt.wantNext || next.rematch != tt.wantRematchAfter {
				t.Errorf("after: champion %q next %d rematch %v", next.champion, next.next, next.rematch)
			}
			if s.champion != "a" || s.next != 1 || s.rematch != tt.rematch || len(s.wins) != 0 {
				t.Errorf("settle changed the showdown it was called on: %+v", s)
			}
		})
	}
}

// TestShowdownRunsToTheEnd plays whole gauntlets of odd and even sizes and
// checks the arithmetic: n-1 battles, the streak, and every shirt but one out.
func TestShowdownRunsToTheEnd(t *testing.T) {
	for n := 0; n <= 12; n++ {
		order := make([]string, n)
		for i := range order {
			order[i] = string(rune('a' + i))
		}
		s := newShowdown(order)
		if s.battles() != max(n-1, 0) {
			t.Fatalf("%d shirts: %d battles", n, s.battles())
		}
		battles := 0
		var out outcome
		for !s.over() {
			// The champion always wins, so its streak is the battle count.
			s, out = s.settle(5, 1)
			battles++
			if out.streak != battles {
				t.Fatalf("%d shirts: streak %d after %d wins", n, out.streak, battles)
			}
		}
		if battles != s.battles() {
			t.Errorf("%d shirts: played %d battles, want %d", n, battles, s.battles())
		}
		if n > 0 && (s.champion != "a" || s.wins["a"] != n-1) {
			t.Errorf("%d shirts: champion %q with %d wins", n, s.champion, s.wins["a"])
		}
		if n == 0 && s.champion != "" {
			t.Errorf("no shirts, but champion %q", s.champion)
		}
	}
}

func TestShowdownStreakResetsWhenTheChampionFalls(t *testing.T) {
	s := newShowdown([]string{"a", "b", "c", "d"})
	s, _ = s.settle(2, 1) // a beats b
	s, out := s.settle(1, 2)
	if out.winner != "c" || out.streak != 1 {
		t.Fatalf("c should take the stage on a streak of 1, got %+v", out)
	}
	s, out = s.settle(1, 0) // c beats d
	if out.streak != 2 || !s.over() || s.wins["a"] != 1 || s.wins["c"] != 2 {
		t.Errorf("end: %+v, wins %v", out, s.wins)
	}
}
