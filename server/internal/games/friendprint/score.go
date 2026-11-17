package friendprint

import (
	"cmp"
	"slices"
)

// standing is one row of the leaderboard.
type standing struct {
	id    string
	score int
	delta int // points from the round being played
	rank  int // 1-based; players on the same score share one
}

// rankPlayers builds the leaderboard for these players: banked is what each
// had before the current round and round what they have earned in it. Highest
// score first, and on equal scores, join order. Equal scores share a rank and
// the next rank skips (1, 1, 3), so a tie for first is two winners rather
// than one picked at random.
func rankPlayers(players []string, banked, round map[string]int) []standing {
	rows := make([]standing, 0, len(players))
	for _, id := range players {
		rows = append(rows, standing{id: id, score: banked[id] + round[id], delta: round[id]})
	}
	// SortStableFunc keeps join order among equal scores. The comparison is
	// reversed (b before a) for highest first.
	slices.SortStableFunc(rows, func(a, b standing) int { return cmp.Compare(b.score, a.score) })
	for i := range rows {
		if i > 0 && rows[i].score == rows[i-1].score {
			rows[i].rank = rows[i-1].rank
		} else {
			rows[i].rank = i + 1
		}
	}
	return rows
}

// winners are everyone ranked first, when anyone scored at all.
func winners(rows []standing) []string {
	var out []string
	for _, r := range rows {
		if r.rank == 1 && r.score > 0 {
			out = append(out, r.id)
		}
	}
	return out
}
