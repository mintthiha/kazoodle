package shirts

import (
	"maps"
	"slices"
)

// showdown is one gauntlet: the shirts in the order they come on stage, the
// one on stage now, and how it is doing. A shirt that wins stays on stage and
// meets the next challenger; a shirt that loses is out. With n shirts that is
// always n-1 battles, odd n or even, which is why a gauntlet needs no byes.
//
// It is a value type: its methods return a changed copy rather than changing
// the receiver. The wins map is the one field that would be shared by a plain
// copy, so the methods that change it copy it first.
type showdown struct {
	order    []string       // shirt ids in the order they come on stage; never changed
	champion string         // on stage now; "" when there are no shirts at all
	next     int            // index into order of the next challenger
	streak   int            // battles in a row the champion has won
	rematch  bool           // the open battle is the rematch after a tie
	wins     map[string]int // battles won in this showdown, per shirt
}

// newShowdown sets up a gauntlet over shirts in this order. The first shirt
// starts on stage.
func newShowdown(order []string) showdown {
	s := showdown{order: slices.Clone(order), next: 1, wins: make(map[string]int)}
	if len(order) > 0 {
		s.champion = order[0]
	}
	return s
}

// battles is how many battles the showdown has in all, rematches not counted.
func (s showdown) battles() int {
	return max(len(s.order)-1, 0)
}

// battle is the number of the open (or next) battle, 1-based.
func (s showdown) battle() int {
	return s.next
}

// over reports whether every challenger has had their battle.
func (s showdown) over() bool {
	return s.next >= len(s.order)
}

// challenger is the shirt meeting the champion in the open battle.
func (s showdown) challenger() string {
	if s.over() {
		return ""
	}
	return s.order[s.next]
}

// outcome is how one battle went.
type outcome struct {
	winner, loser string // both "" when tied is true
	tied          bool   // the vote tied and a rematch follows
	kept          bool   // the rematch tied too and the champion kept its place
	streak        int    // the winner's streak after this battle
}

// settle scores the open battle from its vote counts and returns the
// showdown as it stands afterwards.
//
// A tie gets one rematch. A second tie keeps the shirt already on stage: it has
// already won its place there once, and a coin flip would make a group's
// careful split vote meaningless.
func (s showdown) settle(championVotes, challengerVotes int) (showdown, outcome) {
	next := s
	next.wins = maps.Clone(s.wins)
	challenger := s.challenger()

	if championVotes == challengerVotes && !s.rematch {
		next.rematch = true
		return next, outcome{tied: true}
	}

	out := outcome{kept: championVotes == challengerVotes}
	if challengerVotes > championVotes {
		out.winner, out.loser = challenger, s.champion
		next.champion = challenger
		next.streak = 1
	} else {
		out.winner, out.loser = s.champion, challenger
		next.streak = s.streak + 1
	}
	next.wins[out.winner]++
	next.rematch = false
	next.next++
	out.streak = next.streak
	return next, out
}
