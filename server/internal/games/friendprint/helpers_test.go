package friendprint

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

func newTestGame() *Game {
	return &Game{seed: func() uint64 { return 42 }, times: defaultTimings}
}

func players(n int) []game.Player {
	out := make([]game.Player, n)
	for i := range out {
		out[i] = game.Player{ID: fmt.Sprintf("p%d", i+1), Locale: "en"}
	}
	return out
}

// start begins a match of n players with these options (proto3-JSON, "" for
// the defaults) and returns its first state.
func start(t *testing.T, n int, options string) (*Game, *state) {
	t.Helper()
	g := newTestGame()
	var opts []byte
	if options != "" {
		opts = []byte(options)
	}
	st, _, err := g.Init(players(n), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	return g, st.(*state)
}

func encode(t *testing.T, msg *pb.FriendprintClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func themeMsg(id string) *pb.FriendprintClientMessage {
	return &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_VoteTheme{VoteTheme: &pb.VoteTheme{ThemeId: id}}}
}

func saveMsg(ballot map[string]string) *pb.FriendprintClientMessage {
	return &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_SaveBallot{SaveBallot: &pb.SaveBallot{Assignments: ballot}}}
}

func defenceMsg(word string) *pb.FriendprintClientMessage {
	return &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_SubmitDefence{SubmitDefence: &pb.SubmitDefence{Word: word}}}
}

func tieVoteMsg(id string) *pb.FriendprintClientMessage {
	return &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_VoteTie{VoteTie: &pb.VoteTie{PlayerId: id}}}
}

var (
	lockMsg   = &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_LockIn{LockIn: &pb.LockIn{}}}
	nextMsg   = &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	endMsg    = &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg = &pb.FriendprintClientMessage{Body: &pb.FriendprintClientMessage_Finish{Finish: &pb.Finish{}}}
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
func act(t *testing.T, g *Game, st *state, playerID string, msg *pb.FriendprintClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("%s: %v", playerID, err)
	}
	return next.(*state), effects
}

// host sends a host control from a main screen that has no seat.
func host(t *testing.T, g *Game, st *state, msg *pb.FriendprintClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks the state did not change.
func refused(t *testing.T, g *Game, st *state, playerID string, msg *pb.FriendprintClientMessage, code string) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if got := rejectCode(err); got != code {
		t.Fatalf("%s: got %q, want %q", playerID, got, code)
	}
	if next != game.State(st) || effects != nil {
		t.Fatalf("a refused action changed something")
	}
}

// expire fires the clock of the phase st is in.
func expire(t *testing.T, g *Game, st *state) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{Timer: &game.TimerFired{Tag: st.tag()}})
	if err != nil {
		t.Fatalf("timer: %v", err)
	}
	return next.(*state), effects
}

// msgs are the messages among effects addressed to `to` ("" for broadcasts).
func msgs(effects []game.Effect, to string) []*pb.FriendprintServerMessage {
	var out []*pb.FriendprintServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.FriendprintServerMessage))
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

// rotated is a complete ballot that gives role i to the player k seats after
// seat i. rotated(st, 0) by everyone is a unanimous round; mixing rotations
// is how the tests build ties on purpose.
func rotated(st *state, k int) map[string]string {
	ballot := make(map[string]string, len(st.roles))
	for i, roleID := range st.roles {
		ballot[roleID] = st.cast[(i+k)%len(st.cast)]
	}
	return ballot
}

// toAssign takes a fresh round through its theme vote and role card to the
// matching, nobody voting for a theme.
func toAssign(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	if st.phase != phaseTheme {
		t.Fatalf("toAssign starts at a theme vote, not %s", st.phase)
	}
	st, _ = expire(t, g, st) // → roles
	st, _ = expire(t, g, st) // → assign
	if st.phase != phaseAssign {
		t.Fatalf("got to %s, want assign", st.phase)
	}
	return st
}

// ballotAll has every player still here save and lock rotated(k(i)), where i
// is their seat in the cast, then lets the settle clock open the reveal.
func ballotAll(t *testing.T, g *Game, st *state, k func(seat int) int) (*state, []game.Effect) {
	t.Helper()
	for i, p := range st.cast {
		if !st.isPresent(p) || st.locked[p] {
			continue
		}
		st, _ = act(t, g, st, p, saveMsg(rotated(st, k(i))))
		st, _ = act(t, g, st, p, lockMsg)
	}
	return expire(t, g, st)
}

// unanimous is the k for ballotAll that makes every ballot the same.
func unanimous(int) int { return 0 }

// finishRound lets every clock run out from wherever the round is until the
// next round's theme vote or the final screen.
func finishRound(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	round := st.round
	for range 200 {
		st, _ = expire(t, g, st)
		if st.phase == phaseFinal || (st.phase == phaseTheme && st.round != round) {
			return st
		}
	}
	t.Fatalf("round %d never ended: %s", round+1, st.phase)
	return st
}
