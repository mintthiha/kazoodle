package wordworks

import (
	"testing"
	"time"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

func TestReadOptions(t *testing.T) {
	tests := []struct {
		name  string
		in    *pb.StartOptions
		check func(t *testing.T, o options)
	}{
		{"empty is the spec's defaults", &pb.StartOptions{}, func(t *testing.T, o options) {
			if o.prompts != 2 || o.warmup != 90*time.Second || o.answer != 75*time.Second || o.vote != 30*time.Second {
				t.Errorf("clocks/prompts %+v", o)
			}
			if o.minWords != 5 || o.minTiles != 2 || o.maxTiles != 18 || o.poolSize != 24 {
				t.Errorf("limits %+v", o)
			}
			if !o.helpers || o.consume || o.family || o.named || o.voteChanges || !o.autoSubmit {
				t.Errorf("switches %+v", o)
			}
			sc := o.scoring
			if sc.vote != 1 || sc.win != 3 || sc.words != 1 || sc.team != 1 || !sc.wordCredit || !sc.teamBonus || !sc.tieBonus {
				t.Errorf("scoring %+v", sc)
			}
		}},
		{"out-of-range values are clamped", &pb.StartOptions{
			PromptsPerRound: 9, WarmupSeconds: 5, AnswerSeconds: 999, VoteSeconds: 1,
			MinWarmupWords: 50, MinAnswerTiles: 9, MaxAnswerTiles: 2, PoolSize: 1000,
		}, func(t *testing.T, o options) {
			if o.prompts != 3 || o.warmup != 45*time.Second || o.answer != 150*time.Second || o.vote != 15*time.Second {
				t.Errorf("clocks/prompts %+v", o)
			}
			// The most tiles can never be below the fewest.
			if o.minWords != 10 || o.minTiles != 5 || o.maxTiles != 6 || o.poolSize != 40 {
				t.Errorf("limits %+v", o)
			}
		}},
		{"switches", &pb.StartOptions{
			NoHelperWords: true, ConsumeTiles: true, Content: pb.ContentFilter_CONTENT_FILTER_FAMILY,
			NamedAnswers: true, VoteChanges: true, NoAutoSubmit: true,
			Scoring: &pb.Scoring{NoWordCredit: true, NoTeamBonus: true, NoTieBonus: true, WinBonus: 5},
		}, func(t *testing.T, o options) {
			if o.helpers || !o.consume || !o.family || !o.named || !o.voteChanges || o.autoSubmit {
				t.Errorf("switches %+v", o)
			}
			if sc := o.scoring; sc.wordCredit || sc.teamBonus || sc.tieBonus || sc.win != 5 {
				t.Errorf("scoring %+v", sc)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, readOptions(tt.in)) })
	}
}

func TestPoolFloor(t *testing.T) {
	tests := []struct {
		pool, minTiles, prompts, want int
	}{
		{24, 2, 2, 12},
		{12, 5, 3, 12}, // 15 would be more than the pool itself
		{40, 2, 1, 20},
	}
	for _, tt := range tests {
		o := options{poolSize: tt.pool, minTiles: tt.minTiles, prompts: tt.prompts}
		if got := o.poolFloor(); got != tt.want {
			t.Errorf("%+v: floor %d, want %d", tt, got, tt.want)
		}
	}
}
