package lastcall

import (
	"math/rand/v2"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// greed is the Greed Test: everyone at risk secretly takes some money. Whoever
// took the most and whoever took the least die.
type greed struct{}

const (
	greedLeast = 100
	greedMost  = 2000
	greedStep  = 100
)

// fits needs three: with two, one is always the most and the other the least.
func (greed) fits(risk, _ int) bool { return risk >= 3 }

func (greed) steps(int) []step {
	return []step{{pb.Step_STEP_PLAY, 25 * time.Second}}
}

func (greed) deal(*floor, *rand.Rand) {}

func (greed) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	m, ok := mv.GetMove().(*pb.FloorMove_Take)
	if !ok {
		return game.Reject(codeBadMove, "this step takes an amount")
	}
	if m.Take < greedLeast || m.Take > greedMost || m.Take%greedStep != 0 {
		return game.Reject(codeBadMove, "$%d is not an amount on offer", m.Take)
	}
	f.moves[id] = mv
	return nil
}

// resolve: whoever did not choose has an amount chosen for them. The highest
// and the lowest die, ties included, so if everyone took the same, everyone
// dies. The living keep what they took and the dead keep half.
func (greed) resolve(f *floor, r *rand.Rand) outcome {
	results := f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		res.Score = f.moves[id].GetTake()
		if res.Missed {
			res.Score = int32(greedLeast + greedStep*r.IntN((greedMost-greedLeast)/greedStep+1))
		}
	})
	if len(results) < 2 {
		// Everyone else left: there is no most or least to be.
		return outcome{results: results}
	}
	low, high := results[0].Score, results[0].Score
	for _, res := range results {
		low, high = min(low, res.Score), max(high, res.Score)
	}
	for _, res := range results {
		res.Died = res.Score == low || res.Score == high
		res.Money = res.Score
		if res.Died {
			res.Money /= 2
		}
	}
	return outcome{results: results}
}
