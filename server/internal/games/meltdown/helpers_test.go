package meltdown

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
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

func encode(t *testing.T, msg *pb.MeltdownClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func answerMsg(text string) *pb.MeltdownClientMessage {
	return &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_SubmitAnswer{SubmitAnswer: &pb.SubmitAnswer{Text: text}}}
}

func pickMsg(id string) *pb.MeltdownClientMessage {
	return &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_PickPicture{PickPicture: &pb.PickPicture{PictureId: id}}}
}

func twistMsg(text string) *pb.MeltdownClientMessage {
	return &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_SubmitTwist{SubmitTwist: &pb.SubmitTwist{Text: text}}}
}

func voteMsg(letter string) *pb.MeltdownClientMessage {
	return &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_CastVote{CastVote: &pb.CastVote{PostId: letter}}}
}

var (
	nextMsg   = &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	endMsg    = &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg = &pb.MeltdownClientMessage{Body: &pb.MeltdownClientMessage_Finish{Finish: &pb.Finish{}}}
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
func act(t *testing.T, g *Game, st *state, playerID string, msg *pb.MeltdownClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("%s: %v", playerID, err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks the state did not change.
func refused(t *testing.T, g *Game, st *state, playerID string, msg *pb.MeltdownClientMessage, code string) {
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
func msgs(effects []game.Effect, to string) []*pb.MeltdownServerMessage {
	var out []*pb.MeltdownServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.MeltdownServerMessage))
		}
	}
	return out
}

// find is the first message among msgs that pick accepts, or nil.
func find(ms []*pb.MeltdownServerMessage, pick func(*pb.MeltdownServerMessage) bool) *pb.MeltdownServerMessage {
	for _, m := range ms {
		if pick(m) {
			return m
		}
	}
	return nil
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

// answerAll has every player still here answer, if they have not.
func answerAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		if _, ok := st.entries[p]; !ok {
			st, _ = act(t, g, st, p, answerMsg("answer of "+p))
		}
	}
	return st
}

// pickAll has every player still here pick the first picture offered.
func pickAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		if _, ok := st.entries[p]; !ok {
			st, _ = act(t, g, st, p, pickMsg(st.offers[p][0]))
		}
	}
	return st
}

// twistAll has every player still here with a task twist it.
func twistAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		if task, ok := st.taskOf(p); ok && !task.isPost() {
			st, _ = act(t, g, st, p, twistMsg("twist by "+p))
		}
	}
	return st
}

// voteAll has every voter vote for whatever pick returns for them ("" to
// abstain).
func voteAll(t *testing.T, g *Game, st *state, pick func(st *state, voter string) string) *state {
	t.Helper()
	for _, p := range st.voters {
		if letter := pick(st, p); letter != "" {
			st, _ = act(t, g, st, p, voteMsg(letter))
		}
	}
	return st
}

// firstOther votes for the first post the voter did not make.
func firstOther(st *state, voter string) string {
	for _, author := range st.order {
		if e := st.entries[author]; e.twister != voter {
			return e.post
		}
	}
	return ""
}

// playRound plays the round st is at the intro of, everyone doing everything,
// up to its standings.
func playRound(t *testing.T, g *Game, st *state, vote func(*state, string) string) *state {
	t.Helper()
	if st.phase != phaseIntro {
		t.Fatalf("playRound starts at an intro, not %s", st.phase)
	}
	st, _ = expire(t, g, st)
	if st.phase == phasePick {
		st = pickAll(t, g, st)
	} else {
		st = answerAll(t, g, st)
	}
	st, _ = expire(t, g, st) // the settle clock → shuffle
	st, _ = expire(t, g, st) // → twist
	st = twistAll(t, g, st)
	st, _ = expire(t, g, st) // → vote
	st = voteAll(t, g, st, vote)
	st, _ = expire(t, g, st) // → results
	st, _ = expire(t, g, st) // → standings
	if st.phase != phaseStandings {
		t.Fatalf("round ended in %s", st.phase)
	}
	return st
}

// timeOutRound lets every clock of the current round run out, from wherever
// it is, until the next round's intro or the final screen.
func timeOutRound(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	round := st.round
	for range 20 {
		st, _ = expire(t, g, st)
		if st.phase == phaseFinal || (st.phase == phaseIntro && st.round != round) {
			return st
		}
	}
	t.Fatalf("round %d never ended: %s", round+1, st.phase)
	return st
}
