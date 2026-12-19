package lastcall

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// memory is the Memory Vault: some tiles of a grid light up for a few
// seconds, then everyone at risk repeats them from memory.
type memory struct{}

func (memory) fits(risk, _ int) bool { return risk >= 1 }

func (memory) steps(int) []step {
	return []step{{pb.Step_STEP_WATCH, 5 * time.Second}, {pb.Step_STEP_PLAY, 20 * time.Second}}
}

// vaultFor is how big the grid is and how many tiles light, by round: it grows
// as the match goes on.
func vaultFor(round int) (grid, lit int) {
	switch {
	case round <= 3:
		return 4, 6
	case round <= 6:
		return 5, 8
	default:
		return 5, 10
	}
}

func (memory) deal(f *floor, r *rand.Rand) {
	grid, n := vaultFor(f.round)
	f.grid = grid
	for _, i := range r.Perm(grid * grid)[:n] {
		f.lit = append(f.lit, int32(i))
	}
	slices.Sort(f.lit)
	if f.alone() {
		f.target = n - 2 // one tile wrong costs two: one missed, one too many
	}
}

func (memory) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	m, ok := mv.GetMove().(*pb.FloorMove_Tiles_)
	if !ok {
		return game.Reject(codeBadMove, "this step takes tiles")
	}
	tiles := m.Tiles.GetTiles()
	if len(tiles) > len(f.lit) {
		return game.Reject(codeBadMove, "%d tiles, only %d were lit", len(tiles), len(f.lit))
	}
	seen := make(map[int32]bool)
	for _, t := range tiles {
		if t < 0 || int(t) >= f.grid*f.grid || seen[t] {
			return game.Reject(codeBadMove, "tile %d is off the grid or there twice", t)
		}
		seen[t] = true
	}
	f.moves[id] = mv
	return nil
}

// resolve: right tiles less wrong ones, never below zero. The lowest score
// dies, ties included, but a perfect vault always lives.
func (memory) resolve(f *floor, _ *rand.Rand) outcome {
	results := f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		res.Tiles = f.moves[id].GetTiles().GetTiles()
		score := 0
		for _, t := range res.Tiles {
			if slices.Contains(f.lit, t) {
				score++
			} else {
				score--
			}
		}
		res.Score = int32(max(score, 0))
		res.Money = res.Score * rewardTile
	})
	f.killLowest(results, len(f.lit))
	return outcome{results: results}
}
