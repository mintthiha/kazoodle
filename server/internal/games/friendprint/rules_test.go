package friendprint

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// The tests in this file are for the pure pieces: options, the catalogue,
// one ballot, the counting, the leaderboard and the titles. None of them
// builds a match.

func TestReadOptions(t *testing.T) {
	tests := []struct {
		name string
		in   *pb.StartOptions
		want options
	}{
		{"zero value is the defaults", &pb.StartOptions{}, options{rounds: 3, perRole: 10 * time.Second}},
		{"host's picks", &pb.StartOptions{Rounds: 4, SecondsPerRole: 15}, options{rounds: 4, perRole: 15 * time.Second}},
		{"too low is clamped", &pb.StartOptions{Rounds: 1, SecondsPerRole: 1}, options{rounds: 2, perRole: 5 * time.Second}},
		{"too high is clamped", &pb.StartOptions{Rounds: 9, SecondsPerRole: 99}, options{rounds: 4, perRole: 20 * time.Second}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readOptions(tt.in); got != tt.want {
				t.Errorf("readOptions = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTheShippedCatalogueIsUsable(t *testing.T) {
	// content was loaded (and checked) when the package started; a broken
	// themes.json would have panicked before this test ran. This states the
	// promise where a reader will look for it.
	if err := content.check(); err != nil {
		t.Fatal(err)
	}
	// No theme may be offered with a role named twice, in either language,
	// or two players could be handed cards that read the same.
	for _, th := range content.Themes {
		for _, locale := range locales {
			seen := map[string]bool{}
			for _, r := range th.Roles {
				name := r.in(locale).Name
				if seen[name] {
					t.Errorf("theme %s (%s): two roles are called %q", th.ID, locale, name)
				}
				seen[name] = true
			}
		}
	}
}

func TestLoadRefusesABrokenCatalogue(t *testing.T) {
	good := string(themesJSON)
	tests := []struct {
		name string
		json string
		want string // part of the error
	}{
		{"not JSON", "{", "parsing"},
		{"no themes", `{"themes":[],"fallbackTitles":[]}`, "themes, need"},
		{"a role with a missing string", strings.Replace(good, `"noun": "Planner"`, `"noun": ""`, 1), "missing a string"},
		{"a repeated role id", strings.Replace(good, `"id": "firefighter"`, `"id": "planner"`, 1), "repeated"},
		{"a repeated theme id", strings.Replace(good, `"id": "guild"`, `"id": "office"`, 1), "repeated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("load error = %v, want one mentioning %q", err, tt.want)
			}
		})
	}
}

func TestOfferThemesPrefersUnplayedThemes(t *testing.T) {
	rng := func() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }
	all := content.Themes

	used := map[string]bool{}
	for round := 0; round < maxRounds; round++ {
		offers := offerThemes(all, used, themesOffered, rng())
		if len(offers) != themesOffered {
			t.Fatalf("round %d offered %d themes", round, len(offers))
		}
		for _, id := range offers {
			if used[id] {
				t.Errorf("round %d offered %s again", round, id)
			}
		}
		used[offers[0]] = true
	}

	// Only when the unplayed ones run out does a played theme come back.
	for _, th := range all[:len(all)-1] {
		used[th.ID] = true
	}
	offers := offerThemes(all, used, themesOffered, rng())
	if len(offers) != themesOffered || offers[0] != all[len(all)-1].ID {
		t.Errorf("with one theme left, offers = %v; want it first", offers)
	}
}

func TestPickRolesDealsOnePerPlayer(t *testing.T) {
	th := content.Themes[0]
	for n := minPlayers; n <= maxPlayers; n++ {
		ids := pickRoles(th, n, rand.New(rand.NewPCG(3, uint64(n))))
		if len(ids) != n {
			t.Fatalf("%d players got %d roles", n, len(ids))
		}
		seen := map[string]bool{}
		for _, id := range ids {
			if _, ok := th.roleByID(id); !ok || seen[id] {
				t.Errorf("%d players: role %q is unknown or dealt twice", n, id)
			}
			seen[id] = true
		}
	}
}

func TestCheckBallot(t *testing.T) {
	roles := []string{"r1", "r2", "r3"}
	cast := []string{"a", "b", "c"}
	tests := []struct {
		name     string
		ballot   map[string]string
		wantCode string
		complete bool
	}{
		{"empty is fine, and incomplete", map[string]string{}, "", false},
		{"half filled in", map[string]string{"r1": "a"}, "", false},
		{"complete, one to one", map[string]string{"r1": "c", "r2": "a", "r3": "b"}, "", true},
		{"a role from another round", map[string]string{"r9": "a"}, codeUnknownRole, false},
		{"a player who is not at the table", map[string]string{"r1": "z"}, codeUnknownPlayer, false},
		{"one player given two roles", map[string]string{"r1": "a", "r2": "a"}, codeDuplicatePlayer, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rejectCode(checkBallot(tt.ballot, roles, cast)); got != tt.wantCode {
				t.Errorf("checkBallot = %q, want %q", got, tt.wantCode)
			}
			if got := isComplete(tt.ballot, roles); got != tt.complete {
				t.Errorf("isComplete = %v, want %v", got, tt.complete)
			}
		})
	}
}

func TestCounting(t *testing.T) {
	order := []string{"a", "b", "c", "d"}
	ballots := map[string]map[string]string{
		"a": {"r1": "b", "r2": "a"},
		"b": {"r1": "b", "r2": "c"},
		"c": {"r1": "d", "r2": "c"},
		"d": {"r1": "d"}, // never matched r2
	}

	tests := []struct {
		role        string
		wantLeaders []string
		wantRows    []tallyRow
	}{
		{"r1", []string{"b", "d"}, []tallyRow{{"b", 2}, {"d", 2}}},
		{"r2", []string{"c"}, []tallyRow{{"c", 2}, {"a", 1}}},
		{"r3", nil, nil}, // nobody voted on it: no leader, not a four-way tie
	}
	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			counts := tallyRole(tt.role, ballots)
			if got := leadersOf(counts, order); !slices.Equal(got, tt.wantLeaders) {
				t.Errorf("leaders = %v, want %v", got, tt.wantLeaders)
			}
			if got := sortedTally(counts, order); !slices.Equal(got, tt.wantRows) {
				t.Errorf("tally = %v, want %v", got, tt.wantRows)
			}
		})
	}

	if got := scorersOf("r2", "c", ballots, order); !slices.Equal(got, []string{"b", "c"}) {
		t.Errorf("scorers = %v, want b and c", got)
	}
}

func TestTieVoters(t *testing.T) {
	present := []string{"a", "b", "c", "d"}
	tests := []struct {
		name       string
		candidates []string
		want       []string
	}{
		{"the players who are not tied vote", []string{"a", "c"}, []string{"b", "d"}},
		{"with the whole room tied, everyone votes", present, present},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tieVoters(tt.candidates, present); !slices.Equal(got, tt.want) {
				t.Errorf("tieVoters = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRankPlayers(t *testing.T) {
	rows := rankPlayers(
		[]string{"a", "b", "c", "d"},
		map[string]int{"a": 3, "b": 5, "c": 1},
		map[string]int{"a": 2, "c": 1},
	)
	want := []standing{
		{id: "a", score: 5, delta: 2, rank: 1},
		{id: "b", score: 5, delta: 0, rank: 1}, // level with a: same rank, join order
		{id: "c", score: 2, delta: 1, rank: 3}, // and the next rank skips
		{id: "d", score: 0, delta: 0, rank: 4},
	}
	if !slices.Equal(rows, want) {
		t.Errorf("rankPlayers =\n%+v\nwant\n%+v", rows, want)
	}
	if got := winners(rows); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("winners = %v, want a and b", got)
	}
	if got := winners(rankPlayers([]string{"a", "b"}, nil, nil)); got != nil {
		t.Errorf("nobody scored, yet winners = %v", got)
	}
}

func TestTitleFor(t *testing.T) {
	navigator := words{Adjective: "All-Knowing", Noun: "Navigator", Vibe: "Prepared"}
	snacks := words{Adjective: "Snack-Summoning", Noun: "Provider", Vibe: "Resourceful"}
	joker := words{Adjective: "Dice-Rolling", Noun: "Wild Card", Vibe: "Chaotic"}
	echo := words{Adjective: "Lost", Noun: "lost", Vibe: "Lost"}
	boussole := words{Adjective: "du bon chemin", Noun: "Boussole", Vibe: "sans carte"}
	garde := words{Adjective: "à grignotines", Noun: "Garde-manger", Vibe: "toujours prêt"}
	jokerFR := words{Adjective: "du coup de dés", Noun: "Joker", Vibe: "en roue libre"}

	tests := []struct {
		name   string
		earned []words
		locale string
		want   string
	}{
		{"one role lends both words", []words{navigator}, "en", "The All-Knowing Navigator"},
		{"two roles: first's adjective, last's noun", []words{snacks, navigator}, "en", "The Snack-Summoning Navigator"},
		{"three roles add the middle one's vibe", []words{snacks, joker, navigator}, "en", "The Chaotic Snack-Summoning Navigator"},
		{"four roles still make a three-word title", []words{snacks, navigator, joker, navigator}, "en", "The Chaotic Snack-Summoning Navigator"},
		{"a word is never said twice", []words{echo}, "en", "The lost"},
		{"French puts the noun first", []words{boussole}, "fr", "Boussole du bon chemin"},
		{"French, three roles", []words{garde, jokerFR, boussole}, "fr", "Boussole à grignotines en roue libre"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleFor(tt.earned, tt.locale); got != tt.want {
				t.Errorf("titleFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCleanTextAndCheckWord(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		want     string
		wantCode string
	}{
		{"trimmed", "  spreadsheets ", "spreadsheets", ""},
		{"a hyphen is one word", "never-late", "never-late", ""},
		{"accents count as one character each", strings.Repeat("é", maxDefenceLength), strings.Repeat("é", maxDefenceLength), ""},
		{"empty", " \n ", "", codeWordEmpty},
		{"two words", "trust\tme", "trust me", codeOneWord},
		{"too long", strings.Repeat("x", maxDefenceLength+1), strings.Repeat("x", maxDefenceLength+1), codeWordTooLong},
		{"control characters are dropped", "ca\x00lm", "calm", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := game.CleanText(tt.raw)
			if got != tt.want {
				t.Errorf("CleanText = %q, want %q", got, tt.want)
			}
			if code := rejectCode(checkWord(got)); code != tt.wantCode {
				t.Errorf("checkWord = %q, want %q", code, tt.wantCode)
			}
		})
	}
}
