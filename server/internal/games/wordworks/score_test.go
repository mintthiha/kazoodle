package wordworks

import (
	"fmt"
	"testing"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// scoreTiles: a word tile's id says whose it is ("a1" is Ana's), h1 is a
// house word and c1 a helper.
var scoreTiles = map[string]tile{
	"a1": {id: "a1", source: "ana", kind: pb.TileKind_TILE_KIND_WORD},
	"a2": {id: "a2", source: "ana", kind: pb.TileKind_TILE_KIND_WORD},
	"b1": {id: "b1", source: "ben", kind: pb.TileKind_TILE_KIND_WORD},
	"c1": {id: "c1", kind: pb.TileKind_TILE_KIND_HELPER},
	"d1": {id: "d1", source: "dev", kind: pb.TileKind_TILE_KIND_WORD},
	"e1": {id: "e1", source: "eli", kind: pb.TileKind_TILE_KIND_WORD},
	"h1": {id: "h1", kind: pb.TileKind_TILE_KIND_HOUSE},
}

var defaultScoring = readOptions(&pb.StartOptions{}).scoring

// totals is each player's points from a ledger. fmt prints a map's keys in
// sorted order, so two totals compare as strings.
func totals(ledger []line) string {
	sum := make(map[string]int)
	for _, l := range ledger {
		sum[l.player] += l.amount
	}
	return fmt.Sprint(sum)
}

func TestScorePrompt(t *testing.T) {
	voters := []string{"ana", "ben", "cleo", "dev", "eli"}
	tests := []struct {
		name    string
		answers []answer
		votes   map[string]string
		sc      scoring
		want    string // totals
		winners string
	}{
		{
			name: "votes pay the author, and each contributor once per vote",
			answers: []answer{
				// Cleo used two of Ana's tiles and one of Ben's.
				{letter: "A", author: "cleo", tiles: []string{"a1", "a2", "b1", "c1"}},
				{letter: "B", author: "ana", tiles: []string{"h1", "c1"}},
			},
			votes: map[string]string{"ana": "A", "ben": "A", "dev": "B"},
			sc:    defaultScoring,
			// Cleo: 2 votes + 3 win. Ana: 2 for words (once per vote, not
			// per tile) + 1 vote for B. Ben: 2 for words.
			want:    "map[ana:3 ben:2 cleo:5]",
			winners: "A",
		},
		{
			name: "a tie gives every tied author the win bonus",
			answers: []answer{
				{letter: "A", author: "ana", tiles: []string{"h1"}},
				{letter: "B", author: "ben", tiles: []string{"h1"}},
			},
			votes:   map[string]string{"cleo": "A", "dev": "B"},
			sc:      defaultScoring,
			want:    "map[ana:4 ben:4]",
			winners: "AB",
		},
		{
			name: "with the tie bonus off, a tie pays no bonus",
			answers: []answer{
				{letter: "A", author: "ana", tiles: []string{"h1"}},
				{letter: "B", author: "ben", tiles: []string{"h1"}},
			},
			votes:   map[string]string{"cleo": "A", "dev": "B"},
			sc:      scoring{vote: 1, win: 3, words: 1, team: 1, wordCredit: true, teamBonus: true},
			want:    "map[ana:1 ben:1]",
			winners: "AB",
		},
		{
			name: "no votes, no winner and no points",
			answers: []answer{
				{letter: "A", author: "ana", tiles: []string{"b1", "d1", "e1"}},
				{letter: "B", author: "ben", tiles: []string{"a1"}},
			},
			votes:   map[string]string{},
			sc:      defaultScoring,
			want:    "map[]",
			winners: "",
		},
		{
			name: "three other players' words and a vote earn the team bonus",
			answers: []answer{
				{letter: "A", author: "ana", tiles: []string{"b1", "d1", "e1", "a1"}},
				{letter: "B", author: "ben", tiles: []string{"a1"}},
			},
			votes: map[string]string{"cleo": "A"},
			sc:    defaultScoring,
			// Ana: 1 vote + 3 win + 1 team; her own tile earns her nothing
			// more. Ben, Dev, Eli: 1 each for their words.
			want:    "map[ana:5 ben:1 dev:1 eli:1]",
			winners: "A",
		},
		{
			name: "word credit off pays only the author",
			answers: []answer{
				{letter: "A", author: "cleo", tiles: []string{"a1", "b1", "d1"}},
				{letter: "B", author: "ana", tiles: []string{"h1"}},
			},
			votes:   map[string]string{"ana": "A"},
			sc:      scoring{vote: 1, win: 3, words: 1, team: 1, teamBonus: true, tieBonus: true},
			want:    "map[cleo:5]", // 1 vote + 3 win + 1 team (still three others' words)
			winners: "A",
		},
		{
			name: "custom points",
			answers: []answer{
				{letter: "A", author: "cleo", tiles: []string{"a1"}},
				{letter: "B", author: "ana", tiles: []string{"h1"}},
			},
			votes:   map[string]string{"ben": "A", "dev": "A"},
			sc:      scoring{vote: 2, win: 5, words: 3, team: 1, wordCredit: true, teamBonus: true, tieBonus: true},
			want:    "map[ana:6 cleo:9]",
			winners: "A",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scored, ledger := scorePrompt(tt.answers, tt.votes, voters, scoreTiles, tt.sc, 0)
			if got := totals(ledger); got != tt.want {
				t.Errorf("points %s, want %s", got, tt.want)
			}
			won := ""
			for _, a := range scored {
				if a.winner {
					won += a.letter
				}
				// authorPoints must agree with the ledger.
				sum := 0
				for _, l := range ledger {
					if l.answer == a.letter && l.player == a.author {
						sum += l.amount
					}
				}
				if sum != a.authorPoints {
					t.Errorf("%s: authorPoints %d, ledger says %d", a.letter, a.authorPoints, sum)
				}
			}
			if won != tt.winners {
				t.Errorf("winners %q, want %q", won, tt.winners)
			}
		})
	}
}

func TestTheLedgerSaysWhichVotePaidWhat(t *testing.T) {
	answers := []answer{
		{letter: "A", author: "cleo", tiles: []string{"a1"}},
		{letter: "B", author: "ana", tiles: []string{"h1"}},
	}
	_, ledger := scorePrompt(answers, map[string]string{"ben": "A"}, []string{"ben"}, scoreTiles, defaultScoring, 2)
	want := []line{
		{round: 2, player: "cleo", amount: 1, reason: pb.ScoreReason_SCORE_REASON_VOTE, answer: "A", voter: "ben"},
		{round: 2, player: "ana", amount: 1, reason: pb.ScoreReason_SCORE_REASON_WORDS, answer: "A", voter: "ben"},
		{round: 2, player: "cleo", amount: 3, reason: pb.ScoreReason_SCORE_REASON_WIN, answer: "A"},
	}
	if fmt.Sprint(ledger) != fmt.Sprint(want) {
		t.Errorf("ledger\n %v\nwant\n %v", ledger, want)
	}
}

func TestContributorsSkipTheAuthorAndNobodysTiles(t *testing.T) {
	got := contributors(answer{author: "ana", tiles: []string{"b1", "a1", "h1", "c1", "d1", "a2"}}, scoreTiles)
	want := []contribution{{player: "ben", tiles: 1}, {player: "dev", tiles: 1}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRankPlayers(t *testing.T) {
	ledger := []line{
		{round: 0, player: "ana", amount: 4, reason: pb.ScoreReason_SCORE_REASON_VOTE},
		{round: 1, player: "ben", amount: 3, reason: pb.ScoreReason_SCORE_REASON_WIN},
		{round: 1, player: "ben", amount: 1, reason: pb.ScoreReason_SCORE_REASON_WORDS},
		{round: 1, player: "dev", amount: 9, reason: pb.ScoreReason_SCORE_REASON_TEAM},
	}
	rows := rankPlayers([]string{"ana", "ben", "cleo", "dev"}, []string{"ana", "ben", "cleo"}, ledger, 1)
	got := ""
	for _, r := range rows {
		got += fmt.Sprintf("%s:%d/%d/+%d ", r.id, r.score, r.rank, r.delta)
	}
	// Ana and Ben tie on 4 and share first; Dev left, so is listed last and
	// unranked, points kept.
	if want := "ana:4/1/+0 ben:4/1/+4 cleo:0/3/+0 dev:9/0/+9 "; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if b := rows[1]; b.wins != 3 || b.words != 1 || b.votes != 0 {
		t.Errorf("ben's breakdown %+v", b)
	}
	if w := winners(rows); fmt.Sprint(w) != "[ana ben]" {
		t.Errorf("winners %v", w)
	}
}

func TestNobodyWinsAMatchNobodyScored(t *testing.T) {
	if w := winners(rankPlayers([]string{"a", "b"}, []string{"a", "b"}, nil, 0)); len(w) != 0 {
		t.Errorf("winners %v", w)
	}
}

func TestGalleryAndRevealOrder(t *testing.T) {
	history := []answer{
		{letter: "A", votes: 1, authorPoints: 1},
		{letter: "B", votes: 0},
		{letter: "C", votes: 3, authorPoints: 6},
		{letter: "D", votes: 1, authorPoints: 4},
	}
	got := ""
	for _, a := range gallery(history, 2) {
		got += a.letter
	}
	if got != "CD" {
		t.Errorf("gallery %s, want CD", got)
	}
	got = ""
	for _, a := range revealOrder(history) {
		got += a.letter
	}
	if got != "BADC" {
		t.Errorf("reveal order %s, want BADC", got)
	}
}
