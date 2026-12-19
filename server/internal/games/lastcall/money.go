package lastcall

import (
	"cmp"
	"maps"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// standings is the leaderboard: everyone who started, richest first, players
// who left included and marked. Equal money shares a rank.
func (s *state) standings() []*pb.Standing {
	ids := slices.Clone(s.roster)
	slices.SortFunc(ids, func(a, b string) int {
		if s.ahead(a, b) {
			return -1
		}
		return 1
	})
	out := make([]*pb.Standing, len(ids))
	for i, id := range ids {
		p := s.players[id]
		rank := int32(i + 1)
		if i > 0 && out[i-1].Money == int32(p.money) {
			rank = out[i-1].Rank
		}
		out[i] = &pb.Standing{
			PlayerId: id,
			Rank:     rank,
			Alive:    p.alive,
			Money:    int32(p.money),
			Correct:  int32(p.correct),
			Asked:    int32(p.asked),
			Left:     !s.isPresent(id),
		}
	}
	return out
}

// sortedKeys is a map's keys in order. Ranging over a Go map gives a different
// order every time on purpose, and a game that is a pure function cannot let
// that leak into what it sends.
//
// K and V are type parameters, like generics in TypeScript: any key type that
// can be ordered with <, and any value type at all.
func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	return slices.Sorted(maps.Keys(m))
}
