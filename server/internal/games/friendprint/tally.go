package friendprint

import (
	"cmp"
	"slices"
)

// This file is the counting, kept apart from the state machine so it can be
// tested on plain values. Nothing here reads a clock or sends a message.

// tallyRole counts how many ballots gave a role to each player. Players
// nobody chose are absent from the result.
func tallyRole(roleID string, ballots map[string]map[string]string) map[string]int {
	counts := make(map[string]int)
	for _, ballot := range ballots {
		if playerID := ballot[roleID]; playerID != "" {
			counts[playerID]++
		}
	}
	return counts
}

// tallyVotes counts plain votes: voter -> who they voted for.
func tallyVotes(votes map[string]string) map[string]int {
	counts := make(map[string]int)
	for _, playerID := range votes {
		counts[playerID]++
	}
	return counts
}

// leadersOf is everyone among order with the most votes, in order's order.
// One leader is a winner; several is a tie. When nobody in order has a vote
// it returns nil: no votes is not a twelve-way tie.
//
// order matters because Go deliberately iterates a map in a random order.
// Walking the counts map directly would list the leaders differently on
// every call, and the same match could then play out two ways.
func leadersOf(counts map[string]int, order []string) []string {
	top := 0
	for _, id := range order {
		top = max(top, counts[id])
	}
	if top == 0 {
		return nil
	}
	var out []string
	for _, id := range order {
		if counts[id] == top {
			out = append(out, id)
		}
	}
	return out
}

// scorersOf is everyone among order whose ballot gave the role to winner.
func scorersOf(roleID, winner string, ballots map[string]map[string]string, order []string) []string {
	var out []string
	for _, voter := range order {
		if ballots[voter][roleID] == winner {
			out = append(out, voter)
		}
	}
	return out
}

// tallyRow is one line of a count, for showing it.
type tallyRow struct {
	id    string
	votes int
}

// sortedTally lists everyone among order with at least one vote, most votes
// first and order's order between equals.
func sortedTally(counts map[string]int, order []string) []tallyRow {
	var rows []tallyRow
	for _, id := range order {
		if n := counts[id]; n > 0 {
			rows = append(rows, tallyRow{id: id, votes: n})
		}
	}
	// Stable keeps order's order among equal counts. The comparison is
	// reversed (b before a) for most first.
	slices.SortStableFunc(rows, func(a, b tallyRow) int { return cmp.Compare(b.votes, a.votes) })
	return rows
}

// tieVoters is who votes in a tie-break: everyone still here who is not one
// of the tied players. When that is nobody, because the whole room is tied,
// everyone votes instead (and the vote itself refuses a vote for yourself).
func tieVoters(candidates, present []string) []string {
	var out []string
	for _, id := range present {
		if !slices.Contains(candidates, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return present
	}
	return out
}

// intersect is the members of a that are also in b, in a's order.
func intersect(a, b []string) []string {
	var out []string
	for _, id := range a {
		if slices.Contains(b, id) {
			out = append(out, id)
		}
	}
	return out
}
