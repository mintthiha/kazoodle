package lastcall

import (
	"math/rand/v2"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// betray is Trust or Betray: take the money or refuse it. If everyone refuses,
// everyone lives. If anyone takes it, those who refused die. If everyone takes
// it, everyone dies.
type betray struct{}

// potEach is the money on the table for each player at risk.
const potEach = 1000

// fits needs two: alone, there is nobody to betray.
func (betray) fits(risk, _ int) bool { return risk >= 2 }

func (betray) steps(int) []step {
	return []step{{pb.Step_STEP_PLAY, 25 * time.Second}}
}

func (betray) deal(f *floor, _ *rand.Rand) {
	f.pot = potEach * len(f.risk)
}

func (betray) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	if _, ok := mv.GetMove().(*pb.FloorMove_Betray); !ok {
		return game.Reject(codeBadMove, "this step takes a choice")
	}
	f.moves[id] = mv
	return nil
}

// resolve: saying nothing counts as refusing. Whoever took the money shares
// it, even if it was the last thing they did.
func (betray) resolve(f *floor, _ *rand.Rand) outcome {
	takers := 0
	results := f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		res.Took = f.moves[id].GetBetray()
		if res.Took {
			takers++
		}
	})
	for _, res := range results {
		switch {
		case takers == 0 || len(results) == 1:
			// Nobody took it, or everyone else has left and there was nobody
			// to betray: no deaths.
		case takers == len(results):
			res.Died = true
		default:
			res.Died = !res.Took
		}
		if res.Took {
			res.Money = int32(f.pot / takers)
		}
	}
	return outcome{results: results}
}
