package encore

import (
	"math/rand/v2"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// The advantages. The challenge winner gets the round's advantage (a tie is
// drawn, so there is only ever one holder). They are resolved in a fixed
// order, so two can never conflict: protection (Immunity, Bodyguard) and Vote Block when the
// elimination vote opens, Bonus then Point Swap as the advantage phase
// closes, and Vote Cancel when the votes are counted.

// seasonAdvantages is the advantage for each round. Round one is always
// Immunity, the easiest to explain; the other four are drawn from the rest
// without repeats, so a season shows off most of the set and two seasons
// differ.
func seasonAdvantages(r *rand.Rand) []pb.Advantage {
	rest := []pb.Advantage{
		pb.Advantage_ADVANTAGE_BODYGUARD,
		pb.Advantage_ADVANTAGE_POINT_SWAP,
		pb.Advantage_ADVANTAGE_VOTE_CANCEL,
		pb.Advantage_ADVANTAGE_BONUS,
		pb.Advantage_ADVANTAGE_VOTE_BLOCK,
	}
	r.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	out := []pb.Advantage{pb.Advantage_ADVANTAGE_IMMUNITY}
	return append(out, rest[:len(season)-1]...)
}

// needsTarget reports whether an advantage is aimed at someone. Immunity is
// the only one that is not: it protects its holder, so it plays itself.
func needsTarget(a pb.Advantage) bool {
	return a != pb.Advantage_ADVANTAGE_IMMUNITY
}

// canTarget reports whether holder may use a on target. The target must be
// in the season. Bonus Points and Vote Cancel can be used on yourself; the
// others are about somebody else.
func canTarget(a pb.Advantage, holder, target string, present []string) bool {
	if !slices.Contains(present, target) {
		return false
	}
	switch a {
	case pb.Advantage_ADVANTAGE_BONUS, pb.Advantage_ADVANTAGE_VOTE_CANCEL:
		return true
	case pb.Advantage_ADVANTAGE_BODYGUARD, pb.Advantage_ADVANTAGE_POINT_SWAP, pb.Advantage_ADVANTAGE_VOTE_BLOCK:
		return target != holder
	default:
		return false
	}
}

// play is one advantage as it was used.
type play struct {
	holder string
	target string
}

// playsOf are the advantages actually used this round, in the holders'
// order. Immunity counts as used on its holder; an aimed advantage nobody
// aimed in time is simply lost.
func playsOf(a pb.Advantage, holders map[string]string, order []string) []play {
	var out []play
	for _, id := range order {
		target, ok := holders[id]
		if !ok {
			continue
		}
		if a == pb.Advantage_ADVANTAGE_IMMUNITY {
			target = id
		}
		if target != "" {
			out = append(out, play{holder: id, target: target})
		}
	}
	return out
}

// shields is what the round's plays do to the elimination vote: who cannot
// be voted out, who cannot vote, and how many votes against each contestant
// are thrown out.
func shields(a pb.Advantage, plays []play) (protected, blocked []string, cancels map[string]int) {
	cancels = make(map[string]int)
	for _, p := range plays {
		switch a {
		case pb.Advantage_ADVANTAGE_IMMUNITY, pb.Advantage_ADVANTAGE_BODYGUARD:
			if !slices.Contains(protected, p.target) {
				protected = append(protected, p.target)
			}
		case pb.Advantage_ADVANTAGE_VOTE_BLOCK:
			if !slices.Contains(blocked, p.target) {
				blocked = append(blocked, p.target)
			}
		case pb.Advantage_ADVANTAGE_VOTE_CANCEL:
			cancels[p.target]++
		}
	}
	return protected, blocked, cancels
}
