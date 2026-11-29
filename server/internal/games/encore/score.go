package encore

import (
	"cmp"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// addScore changes one player's score and notes the change for them. Scores
// never go below zero — the brief's recommendation, so nobody is in "score
// debt" — which is why the delta noted is the real change, not the one asked
// for: a penalty against a score of 1 takes 1.
func (s *state) addScore(id string, delta int, why pb.ScoreReason) {
	old := s.scores[id]
	now := max(0, old+delta)
	s.scores[id] = now
	s.news = append(s.news, scoreNews{player: id, score: now, delta: now - old, reason: why})
}

// swapScores trades two players' scores, telling each of them only their own
// new score.
func (s *state) swapScores(a, b string) {
	sa, sb := s.scores[a], s.scores[b]
	s.scores[a], s.scores[b] = sb, sa
	s.news = append(s.news,
		scoreNews{player: a, score: sb, delta: sb - sa, reason: pb.ScoreReason_SCORE_REASON_SWAP},
		scoreNews{player: b, score: sa, delta: sa - sb, reason: pb.ScoreReason_SCORE_REASON_SWAP},
	)
}

// standing is one row of the final leaderboard.
type standing struct {
	id      string
	score   int
	rank    int // 1-based; players on the same score share one
	recasts int
}

// rankPlayers builds the final leaderboard: highest score first, join order
// among equals. Equal scores share a rank and the next rank skips (1, 1, 3),
// so a tie for first is two winners rather than one picked at random.
func rankPlayers(players []string, scores, recasts map[string]int) []standing {
	rows := make([]standing, 0, len(players))
	for _, id := range players {
		rows = append(rows, standing{id: id, score: scores[id], recasts: recasts[id]})
	}
	// SortStableFunc keeps join order among equal scores; b before a gives
	// highest first.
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

// standings is the leaderboard as it stands: the players still here.
func (s *state) standings() []standing {
	return rankPlayers(s.present, s.scores, s.recasts)
}

// winners are everyone ranked first.
func winners(rows []standing) []string {
	var out []string
	for _, r := range rows {
		if r.rank == 1 {
			out = append(out, r.id)
		}
	}
	return out
}
