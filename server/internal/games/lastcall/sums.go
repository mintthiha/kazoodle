package lastcall

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// sums is Quick Calculation: everyone at risk works through the same sums, as
// many as they can before time runs out. It is also the Showdown, because it
// is the one challenge that can always put any number of players in order.
type sums struct{}

const (
	sumsDealt = 40 // more than anyone does in the time
	soloSums  = 8  // how many someone alone on the floor needs
	// sumLock is how long a wrong answer locks a player out, so tapping at
	// random is slower than thinking.
	sumLock = 2 * time.Second
)

// sum is one question of the sequence.
type sum struct {
	text    string
	answer  int
	choices []int32
}

// sumRun is how far one player has got.
type sumRun struct {
	index   int // the sum they are on
	correct int
	// lastRight is when they got their latest right answer. Among players
	// level on sums, whoever got there first is ahead.
	lastRight   time.Time
	lockedUntil time.Time
}

func (sums) fits(risk, _ int) bool { return risk >= 1 }

func (sums) steps(int) []step {
	return []step{{pb.Step_STEP_PLAY, 30 * time.Second}}
}

func (sums) deal(f *floor, r *rand.Rand) {
	for i := range sumsDealt {
		f.sums = append(f.sums, makeSum(i, r))
	}
	if f.alone() {
		f.target = soloSums
	}
}

// makeSum is the i-th sum. The sequence climbs through three bands, so it
// tests speed first and nerve second, and never asks for anything a person
// cannot do in their head.
func makeSum(i int, r *rand.Rand) sum {
	between := func(lo, hi int) int { return lo + r.IntN(hi-lo+1) }
	var s sum
	switch {
	case i < 5: // single digits
		a, b := between(2, 9), between(2, 9)
		if i%2 == 0 {
			s.text, s.answer = fmt.Sprintf("%d + %d", a, b), a+b
		} else {
			s.text, s.answer = fmt.Sprintf("%d − %d", a+b, b), a
		}
	case i < 13: // two digits, and the easy tables
		switch i % 3 {
		case 0:
			a, b := between(11, 49), between(5, 29)
			s.text, s.answer = fmt.Sprintf("%d + %d", a, b), a+b
		case 1:
			a, b := between(3, 6), between(3, 9)
			s.text, s.answer = fmt.Sprintf("%d × %d", a, b), a*b
		default:
			a, b := between(11, 40), between(5, 19)
			s.text, s.answer = fmt.Sprintf("%d − %d", a+b, b), a
		}
	default: // the hard tables, and two steps at once
		a, b := between(6, 12), between(4, 9)
		if i%2 == 0 {
			s.text, s.answer = fmt.Sprintf("%d × %d", a, b), a*b
		} else {
			c := between(2, 15)
			s.text, s.answer = fmt.Sprintf("%d × %d + %d", a, b, c), a*b+c
		}
	}

	// Three wrong answers close enough to tempt.
	s.choices = []int32{int32(s.answer)}
	near := []int{-10, -3, -2, -1, 1, 2, 3, 10}
	for _, j := range r.Perm(len(near)) {
		if wrong := s.answer + near[j]; wrong >= 0 && len(s.choices) < 4 {
			s.choices = append(s.choices, int32(wrong))
		}
	}
	slices.Sort(s.choices)
	return s
}

// play takes one answer. Right or wrong, the player moves on to the next sum;
// a wrong one also locks them out for a moment.
func (sums) play(f *floor, id string, mv *pb.FloorMove, now time.Time) error {
	m, ok := mv.GetMove().(*pb.FloorMove_Sum)
	if !ok {
		return game.Reject(codeBadMove, "this step takes a sum")
	}
	run := f.runs[id] // a missing key gives a zero sumRun, which is the start
	if int(m.Sum.GetIndex()) != run.index {
		// An answer sent twice, or one that crossed with the server's reply.
		return game.Reject(codeAlreadyDone, "%s is on sum %d, not %d", id, run.index, m.Sum.GetIndex())
	}
	if now.Before(run.lockedUntil) {
		return game.Reject(codeLocked, "%s is locked out", id)
	}
	if int(m.Sum.GetAnswer()) == f.sums[run.index].answer {
		run.correct++
		run.lastRight = now
	} else if !now.IsZero() {
		run.lockedUntil = now.Add(sumLock)
	}
	run.index++
	f.runs[id] = run
	return nil
}

// resolve ranks everyone by sums done, then by who got there first. The last
// one dies; players level on both die together. In the Showdown it is the
// other way round: only the first one lives.
func (sums) resolve(f *floor, _ *rand.Rand) outcome {
	results := f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		run := f.runs[id]
		res.Missed = run.index == 0
		res.Score = int32(run.correct)
		res.Money = res.Score * rewardSum
	})
	if len(results) == 0 {
		return outcome{}
	}
	if f.alone() {
		results[0].Died = int(results[0].Score) < f.target
		return outcome{results: results}
	}

	// compare is negative when a did better than b, the convention of
	// slices.SortFunc (and of Array.prototype.sort).
	compare := func(a, b *pb.FloorReveal_Result) int {
		if a.Score != b.Score {
			return int(b.Score - a.Score)
		}
		return f.runs[a.PlayerId].lastRight.Compare(f.runs[b.PlayerId].lastRight)
	}
	ranked := slices.Clone(results)
	// Stable, so players level on everything keep their order in f.risk,
	// which for the Showdown is leaderboard order.
	slices.SortStableFunc(ranked, compare)
	if f.showdown {
		for _, r := range ranked[1:] {
			r.Died = true
		}
		return outcome{results: results}
	}
	last := ranked[len(ranked)-1]
	for _, r := range ranked {
		r.Died = compare(r, last) == 0
	}
	return outcome{results: results}
}
