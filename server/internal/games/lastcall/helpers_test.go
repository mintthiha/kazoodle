package lastcall

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// t0 is when every test's clock starts.
var t0 = time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)

func newTestGame(seed uint64) *Game {
	return &Game{seed: func() uint64 { return seed }, times: defaultTimings}
}

func players(n int) []game.Player {
	out := make([]game.Player, n)
	for i := range out {
		out[i] = game.Player{ID: pid(i + 1), Locale: "en"}
	}
	return out
}

func pid(i int) string { return fmt.Sprintf("p%02d", i) }

// start begins a match of n players with these options (proto3-JSON, "" for
// the defaults) and returns its first state.
func start(t *testing.T, n int, options string) (*Game, *state) {
	t.Helper()
	g := newTestGame(42)
	st, _, err := g.Init(players(n), []byte(options))
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	return g, st.(*state)
}

func encode(t *testing.T, msg *pb.LastcallClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func pickMsg(answer int) *pb.LastcallClientMessage {
	return &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_PickAnswer{PickAnswer: &pb.PickAnswer{Answer: int32(answer)}}}
}

func selectMsg(selected ...int32) *pb.LastcallClientMessage {
	return &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_SubmitSelection{SubmitSelection: &pb.SubmitSelection{Selected: selected}}}
}

func moveMsg(mv *pb.FloorMove) *pb.LastcallClientMessage {
	return &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_FloorMove{FloorMove: mv}}
}

func poisonMove(glass int32) *pb.FloorMove {
	return &pb.FloorMove{Move: &pb.FloorMove_Poison{Poison: glass}}
}
func drinkMove(glass int32) *pb.FloorMove {
	return &pb.FloorMove{Move: &pb.FloorMove_Drink{Drink: glass}}
}
func tilesMove(tiles ...int32) *pb.FloorMove {
	return &pb.FloorMove{Move: &pb.FloorMove_Tiles_{Tiles: &pb.FloorMove_Tiles{Tiles: tiles}}}
}
func wordMove(w string) *pb.FloorMove { return &pb.FloorMove{Move: &pb.FloorMove_Word{Word: w}} }
func sumMove(index, answer int) *pb.FloorMove {
	return &pb.FloorMove{Move: &pb.FloorMove_Sum{Sum: &pb.FloorMove_SumAnswer{Index: int32(index), Answer: int32(answer)}}}
}
func drawMove(points ...int32) *pb.FloorMove {
	return &pb.FloorMove{Move: &pb.FloorMove_Drawing{Drawing: &pb.Drawing{Strokes: []*pb.Stroke{{Points: points}}}}}
}
func takeMove(n int32) *pb.FloorMove   { return &pb.FloorMove{Move: &pb.FloorMove_Take{Take: n}} }
func betrayMove(b bool) *pb.FloorMove  { return &pb.FloorMove{Move: &pb.FloorMove_Betray{Betray: b}} }
func textMove(s string) *pb.FloorMove  { return &pb.FloorMove{Move: &pb.FloorMove_Text{Text: s}} }
func voteMove(id string) *pb.FloorMove { return &pb.FloorMove{Move: &pb.FloorMove_Vote{Vote: id}} }
func betMove(who string) *pb.FloorMove { return &pb.FloorMove{Move: &pb.FloorMove_Bet{Bet: who}} }

var (
	nextMsg   = &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	pauseMsg  = &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_HostPause{HostPause: &pb.HostPause{}}}
	resumeMsg = &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_HostResume{HostResume: &pb.HostResume{}}}
	endMsg    = &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg = &pb.LastcallClientMessage{Body: &pb.LastcallClientMessage_Finish{Finish: &pb.Finish{}}}
)

// rejectCode is the code of a *game.Rejected, "" for nil, and "<other>" for
// any other error.
func rejectCode(err error) string {
	if err == nil {
		return ""
	}
	var r *game.Rejected
	if errors.As(err, &r) {
		return r.Code
	}
	return "<other>"
}

// act sends one player's message and fails the test if it is refused.
func act(t *testing.T, g *Game, st *state, id string, msg *pb.LastcallClientMessage) (*state, []game.Effect) {
	t.Helper()
	return actAt(t, g, st, id, msg, t0)
}

func actAt(t *testing.T, g *Game, st *state, id string, msg *pb.LastcallClientMessage, now time.Time) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: id, Data: encode(t, msg), Now: now})
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return next.(*state), effects
}

// host sends one host control, from a main screen.
func host(t *testing.T, g *Game, st *state, msg *pb.LastcallClientMessage, now time.Time) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, msg), FromHost: true, Now: now})
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks the state did not change.
func refused(t *testing.T, g *Game, st *state, id string, msg *pb.LastcallClientMessage, code string) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: id, Data: encode(t, msg), FromHost: id == "screen", Now: t0})
	if got := rejectCode(err); got != code {
		t.Fatalf("%s: got %q (%v), want %q", id, got, err, code)
	}
	if next != game.State(st) || effects != nil {
		t.Fatalf("a refused action changed something")
	}
}

// expire fires the clock of the phase st is in.
func expire(t *testing.T, g *Game, st *state) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: st.tag()}, Now: t0})
	if err != nil {
		t.Fatalf("timer: %v", err)
	}
	return next.(*state), effects
}

// until lets clocks run out until the match is in a phase.
func until(t *testing.T, g *Game, st *state, want phase) *state {
	t.Helper()
	for range 40 {
		if st.phase == want {
			return st
		}
		st, _ = expire(t, g, st)
	}
	t.Fatalf("never got to %s, still in %s", want, st.phase)
	return nil
}

func leave(t *testing.T, g *Game, st *state, id string) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Leave(st, id)
	if err != nil {
		t.Fatalf("Leave: %v", err)
	}
	return next.(*state), effects
}

// msgs are the messages among effects addressed to `to` ("" for broadcasts).
func msgs(effects []game.Effect, to string) []*pb.LastcallServerMessage {
	var out []*pb.LastcallServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.LastcallServerMessage))
		}
	}
	return out
}

// clock is the Timer among effects, or nil; kept reports a KeepTimer.
func clock(effects []game.Effect) (timer *game.Timer, kept bool) {
	for _, e := range effects {
		switch ef := e.(type) {
		case game.Timer:
			timer = &ef
		case game.KeepTimer:
			kept = true
		}
	}
	return timer, kept
}

// answerAll has everyone here answer the question: wrong lists who gets it
// wrong, everyone else is right.
func answerAll(t *testing.T, g *Game, st *state, wrong ...string) *state {
	t.Helper()
	for _, id := range st.present {
		a := st.question.correct
		if slices.Contains(wrong, id) {
			a = (a + 1) % len(st.question.answers)
		}
		st, _ = act(t, g, st, id, pickMsg(a))
	}
	return st
}

// floorOf makes a challenge as openFloor would, with these players at risk and
// this many others, ready for its first step.
func floorOf(kind pb.Challenge, others int, risk ...string) *floor {
	f := &floor{
		kind: kind, risk: risk, others: others, round: 1, locale: "en",
		steps: challenges[kind].steps(others),
		moves: map[string]*pb.FloorMove{}, helps: map[string]*pb.FloorMove{},
		votes: map[string]string{}, bets: map[string]string{}, runs: map[string]sumRun{},
	}
	f.rules().deal(f, testRand())
	return f
}

func testRand() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

// dead is who an outcome killed, in order.
func dead(o outcome) []string {
	var out []string
	for _, r := range o.results {
		if r.Died {
			out = append(out, r.PlayerId)
		}
	}
	return out
}

// moneyOf is what an outcome paid each player at risk.
func moneyOf(o outcome) map[string]int32 {
	out := make(map[string]int32)
	for _, r := range o.results {
		out[r.PlayerId] = r.Money
	}
	return out
}
