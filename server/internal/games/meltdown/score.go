package meltdown

import (
	"cmp"
	"slices"
)

// This file is the scoring, kept apart from the state machine so it can be
// tested on plain values. Nothing here reads a clock or sends a message.

// scoreRound counts the votes for this round's posts and works out what each
// one earned. posts are the round's posts; votes is voter -> post letter.
//
// The rules (see rules.go for the numbers):
//   - every vote pays the twister 100 and the author 20;
//   - the post with the most votes is the Best Burn and pays a further 150
//     and 30. On a tie for the most, every tied post is a Best Burn: the
//     room liked them equally, and splitting the bonus would make a tie worth
//     less than a narrow loss. A round where nobody voted has no Best Burn;
//   - everything is multiplied by mult (2 in the last round).
//
// It returns the posts with votes and points filled in, in the order given,
// and the round's points by player.
func scoreRound(posts []entry, votes map[string]string, mult int) ([]entry, map[string]int) {
	tally := make(map[string]int)
	for _, letter := range votes {
		tally[letter]++
	}
	top := 0
	for _, p := range posts {
		top = max(top, tally[p.post])
	}

	out := make([]entry, len(posts))
	points := make(map[string]int)
	for i, p := range posts {
		p.votes = tally[p.post]
		p.twisterPoints = p.votes * pointsPerVoteTwister
		p.authorPoints = p.votes * pointsPerVoteAuthor
		p.best = top > 0 && p.votes == top
		if p.best {
			p.twisterPoints += bestBurnTwister
			p.authorPoints += bestBurnAuthor
		}
		p.twisterPoints *= mult
		p.authorPoints *= mult
		points[p.twister] += p.twisterPoints
		points[p.author] += p.authorPoints
		out[i] = p
	}
	return out, points
}

// standing is one row of the leaderboard.
type standing struct {
	id     string
	score  int
	delta  int   // points from the latest round
	rank   int   // 1-based; players on the same score share one
	rounds []int // points from each round, in order
}

// rankPlayers builds the leaderboard for these players from the rounds scored
// so far: highest score first, and on equal scores, join order. Equal scores
// share a rank and the next rank skips (1, 1, 3), so a tie for first is two
// winners rather than one picked at random.
func rankPlayers(players []string, ledger []map[string]int) []standing {
	rows := make([]standing, 0, len(players))
	for _, id := range players {
		row := standing{id: id, rounds: make([]int, len(ledger))}
		for r, pts := range ledger {
			row.rounds[r] = pts[id]
			row.score += pts[id]
		}
		if len(ledger) > 0 {
			row.delta = ledger[len(ledger)-1][id]
		}
		rows = append(rows, row)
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

// byBurn orders posts best first: most votes, then most points to the
// twister (so a doubled last-round post beats an earlier one with the same
// votes), then the earlier post.
func byBurn(a, b entry) int {
	if c := cmp.Compare(b.votes, a.votes); c != 0 {
		return c
	}
	return cmp.Compare(b.twisterPoints, a.twisterPoints)
}

// gallery is the match's most-voted posts, best first, at most n of them. A
// post nobody voted for is left out.
func gallery(history []entry, n int) []entry {
	var out []entry
	for _, e := range history {
		if e.isPost() && e.votes > 0 {
			out = append(out, e)
		}
	}
	// Stable, so posts tied on both counts stay in the order they were made.
	slices.SortStableFunc(out, byBurn)
	if len(out) > n {
		out = out[:n]
	}
	return out
}
