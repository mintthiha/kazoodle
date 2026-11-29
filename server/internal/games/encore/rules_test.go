package encore

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

func TestReadOptions(t *testing.T) {
	tests := []struct {
		in   int32
		want int
	}{{0, 100}, {-5, 100}, {75, 75}, {150, 150}, {10, minPace}, {999, maxPace}}
	for _, tt := range tests {
		if got := readOptions(&pb.StartOptions{PacePercent: tt.in}).pace; got != tt.want {
			t.Errorf("pace %d → %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestTheShippedContentIsUsable(t *testing.T) {
	if _, err := load(contentJSON); err != nil {
		t.Fatal(err)
	}
	for _, ch := range season {
		if n := len(content.Prompts[ch.key]); n < 5 {
			t.Errorf("only %d %s prompts", n, ch.key)
		}
	}
}

func TestLoadRefusesBrokenContent(t *testing.T) {
	good := string(contentJSON)
	tests := []struct {
		name string
		edit func(string) string
	}{
		{"not json", func(string) string { return "{" }},
		{"a round with no prompts", func(s string) string { return strings.Replace(s, `"finale"`, `"finalé"`, 1) }},
		{"a connections prompt with no partner", func(s string) string {
			return strings.Replace(s, "What would you and {partner} get banned", "What would you get banned", 1)
		}},
		{"a missing language", func(s string) string { return strings.Replace(s, `"fr": "Légende du karaoké"`, `"fr": ""`, 1) }},
		{"a recast name with no {name}", func(s string) string { return strings.Replace(s, `"en": "Turbo {name}"`, `"en": "Turbo"`, 1) }},
		{"a repeated look", func(s string) string { return strings.Replace(s, `"id": "shades"`, `"id": "crown"`, 1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edited := tt.edit(good)
			if edited == good && tt.name != "not json" {
				t.Fatal("the edit changed nothing; the test is stale")
			}
			if _, err := load([]byte(edited)); err == nil {
				t.Error("loaded")
			}
		})
	}
}

func TestPairUp(t *testing.T) {
	for n := 2; n <= 12; n++ {
		t.Run(fmt.Sprintf("%d players", n), func(t *testing.T) {
			ids := make([]string, n)
			for i := range ids {
				ids[i] = fmt.Sprintf("p%d", i)
			}
			pairs, order := pairUp(ids, rand.New(rand.NewPCG(1, uint64(n))))
			if len(pairs) != n || len(order) != n {
				t.Fatalf("%d pairs, %d in order", len(pairs), len(order))
			}
			about := map[string]int{}
			for _, w := range ids {
				p, ok := pairs[w]
				if !ok || p == w {
					t.Errorf("%s writes about %q", w, p)
				}
				about[p]++
			}
			for _, w := range ids {
				if about[w] != 1 {
					t.Errorf("%s is written about %d times", w, about[w])
				}
			}
			// A pair is mutual; only a trio is not.
			oneWay := 0
			for w, p := range pairs {
				if pairs[p] != w {
					oneWay++
				}
			}
			if want := 3 * (n % 2); oneWay != want {
				t.Errorf("%d one-way partners, want %d", oneWay, want)
			}
		})
	}
}

func TestVotableFor(t *testing.T) {
	answers := []answer{{id: "a1", author: "p1", text: "x"}, {id: "a2", author: "p2", text: ""}, {id: "a3", author: "p3", text: "y"}}
	tests := []struct {
		voter string
		want  []string
	}{{"p1", []string{"a3"}}, {"p2", []string{"a1", "a3"}}, {"p9", []string{"a1", "a3"}}}
	for _, tt := range tests {
		if got := votableFor(answers, tt.voter); !slices.Equal(got, tt.want) {
			t.Errorf("%s may vote for %v, want %v", tt.voter, got, tt.want)
		}
	}
	if written(answers) != 2 {
		t.Errorf("written = %d", written(answers))
	}
}

func TestTopAuthors(t *testing.T) {
	answers := []answer{{id: "a1", author: "p1", text: "x"}, {id: "a2", author: "p2", text: "y"}, {id: "a3", author: "p3", text: "z"}}
	tests := []struct {
		name   string
		counts map[string]int
		want   []string
	}{
		{"one winner", map[string]int{"a2": 2, "a1": 1}, []string{"p2"}},
		{"a tie", map[string]int{"a1": 1, "a3": 1}, []string{"p1", "p3"}},
		{"no votes", map[string]int{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := topAuthors(answers, tt.counts); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountingAnElimination(t *testing.T) {
	order := []string{"p1", "p2", "p3", "p4"}
	tests := []struct {
		name     string
		votes    map[string]string
		eligible []string
		adjust   map[string]int
		weights  map[string]int
		want     []string
	}{
		{"one leader", map[string]string{"p1": "p2", "p3": "p2", "p2": "p1"}, order, nil, nil, []string{"p2"}},
		{"a tie", map[string]string{"p1": "p2", "p2": "p1"}, order, nil, nil, []string{"p1", "p2"}},
		{"no votes", map[string]string{}, order, nil, nil, nil},
		{"votes for the ineligible count for nothing", map[string]string{"p1": "p2", "p3": "p2", "p2": "p4"}, []string{"p1", "p3", "p4"}, nil, nil, []string{"p4"}},
		{"a cancel breaks a tie", map[string]string{"p1": "p2", "p2": "p1"}, order, map[string]int{"p2": -1}, nil, []string{"p1"}},
		{"a cancel never goes below zero", map[string]string{"p1": "p2"}, order, map[string]int{"p3": -2}, nil, []string{"p2"}},
		{"a nomination breaks a tie", map[string]string{"p1": "p2", "p2": "p1"}, order, map[string]int{"p2": 1}, nil, []string{"p2"}},
		{"a nomination alone leads", map[string]string{}, order, map[string]int{"p3": 1}, nil, []string{"p3"}},
		{"a nomination for the ineligible counts for nothing", map[string]string{"p1": "p2"}, []string{"p1", "p2"}, map[string]int{"p3": 1}, nil, []string{"p2"}},
		{"a double vote outweighs one", map[string]string{"p1": "p2", "p2": "p3", "p4": "p3"}, order, nil, map[string]int{"p1": 2}, []string{"p2", "p3"}},
		{"a double vote breaks a tie", map[string]string{"p1": "p2", "p2": "p1"}, order, nil, map[string]int{"p1": 2}, []string{"p2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counts := countedVotes(tt.votes, tt.eligible, tt.adjust, tt.weights)
			for id, n := range counts {
				if n < 0 {
					t.Errorf("%s has %d votes", id, n)
				}
			}
			if got := leaders(counts, tt.eligible); !slices.Equal(got, tt.want) {
				t.Errorf("leaders %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEligibleOf(t *testing.T) {
	present := []string{"p1", "p2", "p3"}
	tests := []struct {
		name                  string
		candidates, protected []string
		want                  []string
	}{
		{"nobody protected", present, nil, present},
		{"one protected", present, []string{"p2"}, []string{"p1", "p3"}},
		{"everyone protected lifts it", present, present, present},
		{"a candidate who left", []string{"p1", "p4"}, nil, []string{"p1"}},
		{"every candidate left", []string{"p4", "p5"}, nil, present},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := eligibleOf(tt.candidates, tt.protected, present); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSeasonAdvantages(t *testing.T) {
	for seed := range uint64(20) {
		got := seasonAdvantages(rand.New(rand.NewPCG(seed, 0)))
		if len(got) != len(season) || got[0] != pb.Advantage_ADVANTAGE_IMMUNITY {
			t.Fatalf("seed %d: %v", seed, got)
		}
		seen := map[pb.Advantage]bool{}
		for _, a := range got {
			if seen[a] || a == pb.Advantage_ADVANTAGE_UNSPECIFIED {
				t.Fatalf("seed %d repeats or blanks: %v", seed, got)
			}
			seen[a] = true
		}
	}
}

func TestCanTarget(t *testing.T) {
	present := []string{"p1", "p2"}
	tests := []struct {
		adv         pb.Advantage
		self, other bool
	}{
		{pb.Advantage_ADVANTAGE_BODYGUARD, false, true},
		{pb.Advantage_ADVANTAGE_POINT_SWAP, false, true},
		{pb.Advantage_ADVANTAGE_VOTE_BLOCK, false, true},
		{pb.Advantage_ADVANTAGE_VOTE_CANCEL, true, true},
		{pb.Advantage_ADVANTAGE_BONUS, true, true},
		{pb.Advantage_ADVANTAGE_NOMINATION, false, true},
		{pb.Advantage_ADVANTAGE_IMMUNITY, false, false},
		{pb.Advantage_ADVANTAGE_DOUBLE_VOTE, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.adv.String(), func(t *testing.T) {
			if got := canTarget(tt.adv, "p1", "p1", present); got != tt.self {
				t.Errorf("on yourself: %v", got)
			}
			if got := canTarget(tt.adv, "p1", "p2", present); got != tt.other {
				t.Errorf("on someone else: %v", got)
			}
			if canTarget(tt.adv, "p1", "gone", present) {
				t.Error("on someone not playing")
			}
		})
	}
	if needsTarget(pb.Advantage_ADVANTAGE_IMMUNITY) || needsTarget(pb.Advantage_ADVANTAGE_DOUBLE_VOTE) ||
		!needsTarget(pb.Advantage_ADVANTAGE_BONUS) || !needsTarget(pb.Advantage_ADVANTAGE_NOMINATION) {
		t.Error("needsTarget")
	}
}

func TestPlaysAndShields(t *testing.T) {
	order := []string{"p1", "p2", "p3"}
	holders := map[string]string{"p1": "p3", "p2": ""}

	for _, a := range []pb.Advantage{pb.Advantage_ADVANTAGE_IMMUNITY, pb.Advantage_ADVANTAGE_DOUBLE_VOTE} {
		if got := playsOf(a, holders, order); len(got) != 2 || got[0] != (play{"p1", "p1"}) || got[1] != (play{"p2", "p2"}) {
			t.Errorf("%v plays itself: %v", a, got)
		}
	}
	plays := playsOf(pb.Advantage_ADVANTAGE_VOTE_CANCEL, holders, order)
	if len(plays) != 1 || plays[0] != (play{"p1", "p3"}) {
		t.Fatalf("an unaimed advantage is lost: %v", plays)
	}

	two := []play{{"p1", "p3"}, {"p2", "p3"}}
	protected, _, _, _ := shields(pb.Advantage_ADVANTAGE_BODYGUARD, two)
	if !slices.Equal(protected, []string{"p3"}) {
		t.Errorf("protected %v", protected)
	}
	_, blocked, _, _ := shields(pb.Advantage_ADVANTAGE_VOTE_BLOCK, two)
	if !slices.Equal(blocked, []string{"p3"}) {
		t.Errorf("blocked %v", blocked)
	}
	// Two cancels on one contestant are two votes thrown out; two
	// nominations, two votes added.
	if _, _, adjust, _ := shields(pb.Advantage_ADVANTAGE_VOTE_CANCEL, two); adjust["p3"] != -2 {
		t.Errorf("cancels %v", adjust)
	}
	if _, _, adjust, _ := shields(pb.Advantage_ADVANTAGE_NOMINATION, two); adjust["p3"] != 2 {
		t.Errorf("nominations %v", adjust)
	}
	if _, _, _, weights := shields(pb.Advantage_ADVANTAGE_DOUBLE_VOTE, []play{{"p1", "p1"}}); weights["p1"] != 2 || len(weights) != 1 {
		t.Errorf("weights %v", weights)
	}
}

func TestRankPlayers(t *testing.T) {
	rows := rankPlayers([]string{"a", "b", "c", "d"}, map[string]int{"a": 3, "b": 7, "c": 7, "d": 0}, map[string]int{"a": 2})
	var got []string
	for _, r := range rows {
		got = append(got, fmt.Sprintf("%s:%d:%d", r.id, r.score, r.rank))
	}
	if want := []string{"b:7:1", "c:7:1", "a:3:3", "d:0:4"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if rows[2].recasts != 2 {
		t.Errorf("recasts %d", rows[2].recasts)
	}
	if w := winners(rows); !slices.Equal(w, []string{"b", "c"}) {
		t.Errorf("winners %v", w)
	}
}

func TestRecastChangesEverythingButThePlayer(t *testing.T) {
	c := contestant{name: "Maya", tag: "Spy", lookID: "crown", version: 1}
	taken := []string{"Leo", "Ana"}
	for seed := range uint64(50) {
		r := rand.New(rand.NewPCG(seed, 0))
		for _, locale := range locales {
			next := recastOf(c, "Maya", taken, locale, r)
			if next.name == c.name || next.tag == c.tag || next.lookID == c.lookID || next.version != 2 {
				t.Fatalf("%+v → %+v", c, next)
			}
			if !oneVowelOff(c.name, next.name) || !slices.Equal(next.previous, []string{"Maya"}) {
				t.Fatalf("Maya came back as %q, history %v", next.name, next.previous)
			}
			// A second recast changes it all again, and never back to Maya.
			again := recastOf(next, "Maya", taken, locale, r)
			if again.name == next.name || again.tag == next.tag || again.lookID == next.lookID || again.version != 3 {
				t.Fatalf("%+v → %+v", next, again)
			}
			if strings.EqualFold(again.name, "Maya") || !slices.Equal(again.previous, []string{"Maya", next.name}) {
				t.Fatalf("second recast %q, history %v", again.name, again.previous)
			}
		}
	}
	// recastOf built new history slices; the original is untouched.
	if c.previous != nil {
		t.Errorf("the old contestant's history changed: %v", c.previous)
	}
}

func TestSwapVowel(t *testing.T) {
	tests := []struct {
		name  string
		avoid []string
		ok    bool
		oneOf []string // when set, the result must be one of these
	}{
		{name: "Maya", ok: true},
		{name: "Élodie", ok: true}, // the plain vowels change; É stays
		{name: "ADA", ok: true},    // case is kept
		{name: "Bryn", ok: false},  // no vowel to change
		{name: "陈伟", ok: false},    // nor here
		{name: "Al", avoid: []string{"el", "IL", "Ol"}, ok: true, oneOf: []string{"Ul"}},
		{name: "Al", avoid: []string{"El", "Il", "Ol", "Ul"}, ok: false}, // every swap is taken
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for seed := range uint64(20) {
				got, ok := swapVowel(tt.name, tt.avoid, rand.New(rand.NewPCG(seed, 1)))
				if ok != tt.ok {
					t.Fatalf("seed %d: %q, %v", seed, got, ok)
				}
				if !ok {
					continue
				}
				if !oneVowelOff(tt.name, got) || nameTaken(got, tt.avoid) {
					t.Fatalf("seed %d: %q → %q", seed, tt.name, got)
				}
				if tt.oneOf != nil && !slices.Contains(tt.oneOf, got) {
					t.Fatalf("seed %d: %q, want one of %v", seed, got, tt.oneOf)
				}
			}
		})
	}
}

func TestANameWithNoVowelGetsAVariation(t *testing.T) {
	c := contestant{name: "Bryn", tag: "Spy", lookID: "crown", version: 1}
	for seed := range uint64(20) {
		next := recastOf(c, "Bryn", nil, "en", rand.New(rand.NewPCG(seed, 2)))
		if !strings.Contains(next.name, "Bryn") || next.name == "Bryn" {
			t.Fatalf("seed %d: Bryn came back as %q", seed, next.name)
		}
	}
	// With every pattern taken, a number is added.
	var all []string
	for _, n := range content.Recast.Names {
		all = append(all, strings.ReplaceAll(n.in("en"), "{name}", "Bryn"))
	}
	if got := variation("Bryn", append(all, "Bryn 2"), "en", rand.New(rand.NewPCG(1, 1))); got != "Bryn 3" {
		t.Errorf("with every pattern taken: %q", got)
	}
}

func TestAddScore(t *testing.T) {
	s := &state{scores: map[string]int{"a": 1}}
	s.addScore("a", -2, pb.ScoreReason_SCORE_REASON_RECAST)
	s.addScore("a", 3, pb.ScoreReason_SCORE_REASON_CHALLENGE)
	s.scores["b"] = 9
	s.swapScores("a", "b")
	want := []scoreNews{
		{"a", 0, -1, pb.ScoreReason_SCORE_REASON_RECAST},
		{"a", 3, 3, pb.ScoreReason_SCORE_REASON_CHALLENGE},
		{"a", 9, 6, pb.ScoreReason_SCORE_REASON_SWAP},
		{"b", 3, -6, pb.ScoreReason_SCORE_REASON_SWAP},
	}
	if !slices.Equal(s.news, want) {
		t.Errorf("news %v", s.news)
	}
}
