package wordworks

import (
	"cmp"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// This file is the scoring, kept apart from the state machine so it can be
// tested on plain values. Nothing here reads a clock or sends a message.
//
// Points are never kept as running totals. Every point paid is a line in a
// ledger saying who got it, how many, why, from which answer and from whose
// vote, and every score on screen is a sum over those lines. That is what lets
// a results screen show the breakdown, a restarted round take back exactly
// its own points, and a test check one rule at a time.

// answer is one player's answer to the current prompt, and once the vote is
// in, what it earned. Its slices are never written into after they are made,
// so copying an answer and sharing them is safe.
type answer struct {
	letter string   // "A".."J" once voting opens
	author string   // who built it
	tiles  []string // tile ids, in order
	text   string   // the tiles joined into a sentence
	auto   bool     // the clock ran out and the draft was submitted for them
	round  int      // 0-based
	prompt string   // the prompt id it answers

	// Filled in by scorePrompt.
	votes         int
	voters        []string // in join order
	authorPoints  int
	winner        bool
	team          bool
	contributions []contribution
}

// contribution is what one other player whose words are in an answer earned
// from it.
type contribution struct {
	player string
	tiles  int // how many of their tiles the answer uses
	points int
}

// line is one entry in the score ledger.
type line struct {
	round  int // 0-based
	player string
	amount int
	reason pb.ScoreReason
	answer string // the answer's letter
	voter  string // "" for a bonus
}

// contributors are the players other than the author whose words an answer
// uses, in the order their first tile appears, each with how many tiles.
// House and helper tiles belong to nobody and are not counted.
func contributors(a answer, tiles map[string]tile) []contribution {
	var out []contribution
	at := make(map[string]int) // player -> index in out
	for _, id := range a.tiles {
		t := tiles[id]
		if t.source == "" || t.source == a.author {
			continue
		}
		i, seen := at[t.source]
		if !seen {
			i = len(out)
			at[t.source] = i
			out = append(out, contribution{player: t.source})
		}
		out[i].tiles++
	}
	return out
}

// scorePrompt counts the votes for one prompt's answers and pays them out.
// votes is voter -> answer letter; voterOrder fixes the order the ledger is
// written in, so the same votes always give the same lines.
//
// The rules (see rules.go for the default numbers):
//   - every vote pays the author sc.vote;
//   - every vote also pays sc.words to each other player whose words are in
//     the answer, once per vote however many of their tiles it uses;
//   - the most-voted answer pays its author sc.win. Answers tied on the most
//     all win; with sc.tieBonus off, a tie pays none of them the bonus. No
//     votes at all means no winner;
//   - an answer with at least one vote that uses words from teamSize or more
//     other players pays its author sc.team.
//
// It returns the answers in the order given with their results filled in,
// and the ledger lines, in a fixed order.
func scorePrompt(answers []answer, votes map[string]string, voterOrder []string, tiles map[string]tile, sc scoring, round int) ([]answer, []line) {
	byLetter := make(map[string][]string)
	for _, v := range voterOrder {
		if letter, ok := votes[v]; ok {
			byLetter[letter] = append(byLetter[letter], v)
		}
	}
	top, topCount := 0, 0
	for _, a := range answers {
		n := len(byLetter[a.letter])
		switch {
		case n > top:
			top, topCount = n, 1
		case n == top && n > 0:
			topCount++
		}
	}

	out := make([]answer, len(answers))
	var ledger []line
	for i, a := range answers {
		a.voters = byLetter[a.letter]
		a.votes = len(a.voters)
		a.contributions = contributors(a, tiles)
		pay := func(player string, amount int, reason pb.ScoreReason, voter string) {
			ledger = append(ledger, line{round: round, player: player, amount: amount, reason: reason, answer: a.letter, voter: voter})
			if player == a.author {
				a.authorPoints += amount
			}
		}

		for _, v := range a.voters {
			pay(a.author, sc.vote, pb.ScoreReason_SCORE_REASON_VOTE, v)
			if !sc.wordCredit {
				continue
			}
			for c := range a.contributions {
				pay(a.contributions[c].player, sc.words, pb.ScoreReason_SCORE_REASON_WORDS, v)
				a.contributions[c].points += sc.words
			}
		}
		a.winner = top > 0 && a.votes == top
		if a.winner && (topCount == 1 || sc.tieBonus) {
			pay(a.author, sc.win, pb.ScoreReason_SCORE_REASON_WIN, "")
		}
		if sc.teamBonus && a.votes > 0 && len(a.contributions) >= teamSize {
			a.team = true
			pay(a.author, sc.team, pb.ScoreReason_SCORE_REASON_TEAM, "")
		}
		out[i] = a
	}
	return out, ledger
}

// revealOrder sorts answers for their results: fewest votes first, so the
// reveal builds up to the winner. The sort is stable, so answers on equal
// votes keep the order they were shown in.
func revealOrder(answers []answer) []answer {
	out := slices.Clone(answers)
	slices.SortStableFunc(out, func(a, b answer) int {
		if c := cmp.Compare(a.votes, b.votes); c != 0 {
			return c
		}
		return cmp.Compare(a.authorPoints, b.authorPoints)
	})
	return out
}

// standing is one row of the leaderboard.
type standing struct {
	id    string
	score int
	delta int // points from the round being played
	rank  int // 1-based; players on the same score share one; 0 for a leaver
	left  bool
	// The score by reason.
	votes, wins, words, team int
}

// rankPlayers builds the leaderboard from the ledger: everyone still here,
// highest score first and on equal scores join order, sharing ranks on a tie
// (1, 1, 3); then everyone who left, unranked, their points kept.
func rankPlayers(roster, present []string, ledger []line, round int) []standing {
	rows := make([]standing, 0, len(roster))
	for _, id := range roster {
		row := standing{id: id, left: !slices.Contains(present, id)}
		for _, l := range ledger {
			if l.player != id {
				continue
			}
			row.score += l.amount
			if l.round == round {
				row.delta += l.amount
			}
			switch l.reason {
			case pb.ScoreReason_SCORE_REASON_VOTE:
				row.votes += l.amount
			case pb.ScoreReason_SCORE_REASON_WIN:
				row.wins += l.amount
			case pb.ScoreReason_SCORE_REASON_WORDS:
				row.words += l.amount
			case pb.ScoreReason_SCORE_REASON_TEAM:
				row.team += l.amount
			}
		}
		rows = append(rows, row)
	}
	// Here first, then by score. SortStableFunc keeps join order among
	// equals; comparing b before a sorts highest first.
	slices.SortStableFunc(rows, func(a, b standing) int {
		if a.left != b.left {
			if a.left {
				return 1
			}
			return -1
		}
		return cmp.Compare(b.score, a.score)
	})
	for i := range rows {
		switch {
		case rows[i].left:
			rows[i].rank = 0
		case i > 0 && rows[i].score == rows[i-1].score:
			rows[i].rank = rows[i-1].rank
		default:
			rows[i].rank = i + 1
		}
	}
	return rows
}

// winners are everyone still here ranked first, when anyone scored at all.
func winners(rows []standing) []string {
	var out []string
	for _, r := range rows {
		if r.rank == 1 && r.score > 0 {
			out = append(out, r.id)
		}
	}
	return out
}

// gallery is the match's most-voted answers, best first, at most n of them.
// An answer nobody voted for is left out.
func gallery(history []answer, n int) []answer {
	var out []answer
	for _, a := range history {
		if a.votes > 0 {
			out = append(out, a)
		}
	}
	slices.SortStableFunc(out, func(a, b answer) int {
		if c := cmp.Compare(b.votes, a.votes); c != 0 {
			return c
		}
		return cmp.Compare(b.authorPoints, a.authorPoints)
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}
