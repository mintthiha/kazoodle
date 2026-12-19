package lastcall

import (
	"math/rand/v2"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// poison is the Poisoned Choice: everyone who is safe secretly poisons a
// glass, then everyone at risk drinks one.
type poison struct{}

// The glasses set out: always cleanGlasses more than there are poisoners, so a
// full table of them can never poison every one.
const (
	cleanGlasses = 3
	minGlasses   = 5
)

func (poison) fits(risk, _ int) bool { return risk >= 1 }

// steps: with nobody safe there is nobody to poison anything, so the house
// does it and the challenge goes straight to the drinking.
func (poison) steps(others int) []step {
	drink := step{pb.Step_STEP_PLAY, 15 * time.Second}
	if others == 0 {
		return []step{drink}
	}
	return []step{{pb.Step_STEP_POISON, 15 * time.Second}, drink}
}

func (poison) deal(f *floor, _ *rand.Rand) {
	f.glasses = max(minGlasses, f.others+cleanGlasses)
}

func (poison) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	var glass int32
	var into map[string]*pb.FloorMove
	switch m := mv.GetMove().(type) {
	case *pb.FloorMove_Poison:
		if !f.at(pb.Step_STEP_POISON) {
			return game.Reject(codeBadMove, "the poisoning is over")
		}
		glass, into = m.Poison, f.helps
	case *pb.FloorMove_Drink:
		if !f.at(pb.Step_STEP_PLAY) {
			return game.Reject(codeBadMove, "nobody is drinking yet")
		}
		glass, into = m.Drink, f.moves
	default:
		return game.Reject(codeBadMove, "this challenge takes a glass")
	}
	if glass < 0 || int(glass) >= f.glasses {
		return game.Reject(codeBadMove, "there is no glass %d", glass)
	}
	// into is f.helps or f.moves itself, not a copy: a map variable refers to
	// the one map, the way an object variable does in TypeScript.
	into[id] = mv
	return nil
}

// resolve: whoever did not choose is handed a random glass, and if nobody
// poisoned one the house does. Every poisoner is paid for each victim of their
// glass, even when several chose the same one.
func (poison) resolve(f *floor, r *rand.Rand) outcome {
	house := int32(r.IntN(f.glasses))
	poisoned := make(map[int32]bool)
	for _, mv := range f.helps {
		poisoned[mv.GetPoison()] = true
	}
	if len(poisoned) == 0 {
		poisoned[house] = true
	}

	victims := make(map[int32]int)
	var out outcome
	out.results = f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		res.Glass = f.moves[id].GetDrink()
		if res.Missed {
			res.Glass = int32(r.IntN(f.glasses))
		}
		res.Died = poisoned[res.Glass]
		if res.Died {
			victims[res.Glass]++
		}
	})
	for _, id := range sortedKeys(f.helps) {
		glass := f.helps[id].GetPoison()
		out.poisonings = append(out.poisonings, &pb.FloorReveal_Poisoning{
			PlayerId: id,
			Glass:    glass,
			Money:    int32(victims[glass] * rewardPoisoner),
		})
	}
	if len(out.poisonings) == 0 {
		out.poisonings = []*pb.FloorReveal_Poisoning{{Glass: house}}
	}
	return out
}
