package encore

import "slices"

// The counting rules, for the challenge vote and the elimination vote. Pure
// functions over plain maps and slices, so every edge case has a table test.

// votableFor is the ids of the answers voter may vote for: every answer that
// has words, except their own.
func votableFor(answers []answer, voter string) []string {
	var ids []string
	for _, a := range answers {
		if a.text != "" && a.author != voter {
			ids = append(ids, a.id)
		}
	}
	return ids
}

// written is how many answers have words in them.
func written(answers []answer) int {
	n := 0
	for _, a := range answers {
		if a.text != "" {
			n++
		}
	}
	return n
}

// tally counts how many times each value appears in votes (voter → choice).
func tally(votes map[string]string) map[string]int {
	counts := make(map[string]int, len(votes))
	for _, choice := range votes {
		counts[choice]++
	}
	return counts
}

// topAuthors are the authors of the answers with the most votes, in display
// order: several on a tie, none when no answer got a vote.
func topAuthors(answers []answer, counts map[string]int) []string {
	best := 0
	for _, a := range answers {
		best = max(best, counts[a.id])
	}
	if best == 0 {
		return nil
	}
	var out []string
	for _, a := range answers {
		if counts[a.id] == best {
			out = append(out, a.author)
		}
	}
	return out
}

// weightedTally is an elimination tally: like tally, but a voter in weights
// casts that many votes instead of one (Double Vote).
func weightedTally(votes map[string]string, weights map[string]int) map[string]int {
	counts := make(map[string]int, len(votes))
	for voter, choice := range votes {
		w := weights[voter] // a missing key reads as 0, the zero value
		if w == 0 {
			w = 1
		}
		counts[choice] += w
	}
	return counts
}

// countedVotes is the elimination count that decides: the weighted votes for
// each eligible contestant, plus the adjustments advantages made (a
// Nomination adds one, a Vote Cancel takes one away), never below zero.
// Votes for anyone not eligible — protected, or gone — count for nothing.
func countedVotes(votes map[string]string, eligible []string, adjust, weights map[string]int) map[string]int {
	raw := weightedTally(votes, weights)
	out := make(map[string]int, len(eligible))
	for _, id := range eligible {
		out[id] = max(0, raw[id]+adjust[id])
	}
	return out
}

// leaders are the contestants in order with the most votes in counts, in
// order's order. Nil when nobody has a vote at all.
func leaders(counts map[string]int, order []string) []string {
	best := 0
	for _, id := range order {
		best = max(best, counts[id])
	}
	if best == 0 {
		return nil
	}
	var out []string
	for _, id := range order {
		if counts[id] == best {
			out = append(out, id)
		}
	}
	return out
}

// eligibleOf is who can actually be voted out: the candidates still here,
// minus the protected. If protection would leave nobody, it is lifted —
// the brief asks for this edge to be decided in code rather than allowed to
// stall the round — and if everyone has left, the vote falls back to
// whoever is still present.
func eligibleOf(candidates, protected, present []string) []string {
	here := intersect(candidates, present)
	if len(here) == 0 {
		here = present
	}
	var open []string
	for _, id := range here {
		if !slices.Contains(protected, id) {
			open = append(open, id)
		}
	}
	if len(open) == 0 {
		return here
	}
	return open
}
