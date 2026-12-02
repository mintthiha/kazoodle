package wordworks

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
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

func encode(t *testing.T, msg *pb.WordworksClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func warmupMsg(index int, text string) *pb.WordworksClientMessage {
	return &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_SubmitWarmup{SubmitWarmup: &pb.SubmitWarmup{Index: int32(index), Text: text}}}
}

func draftMsg(ids ...string) *pb.WordworksClientMessage {
	return &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_SaveDraft{SaveDraft: &pb.SaveDraft{TileIds: ids}}}
}

func answerMsg(ids ...string) *pb.WordworksClientMessage {
	return &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_SubmitAnswer{SubmitAnswer: &pb.SubmitAnswer{TileIds: ids}}}
}

func voteMsg(letter string) *pb.WordworksClientMessage {
	return &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_CastVote{CastVote: &pb.CastVote{AnswerId: letter}}}
}

var (
	nextMsg    = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	pauseMsg   = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_HostPause{HostPause: &pb.HostPause{}}}
	resumeMsg  = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_HostResume{HostResume: &pb.HostResume{}}}
	restartMsg = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_HostRestartRound{HostRestartRound: &pb.HostRestartRound{}}}
	endMsg     = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg  = &pb.WordworksClientMessage{Body: &pb.WordworksClientMessage_Finish{Finish: &pb.Finish{}}}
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
func act(t *testing.T, g *Game, st *state, playerID string, msg *pb.WordworksClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("%s: %v", playerID, err)
	}
	return next.(*state), effects
}

// host sends one host control, at a given time ("zero" for unknown).
func host(t *testing.T, g *Game, st *state, msg *pb.WordworksClientMessage, now time.Time) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, msg), FromHost: true, Now: now})
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks the state did not change.
func refused(t *testing.T, g *Game, st *state, playerID string, msg *pb.WordworksClientMessage, code string) {
	t.Helper()
	ev := game.Event{PlayerID: playerID, Data: encode(t, msg), FromHost: playerID == "screen"}
	next, effects, err := g.Advance(st, ev)
	if got := rejectCode(err); got != code {
		t.Fatalf("%s: got %q (%v), want %q", playerID, got, err, code)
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
func msgs(effects []game.Effect, to string) []*pb.WordworksServerMessage {
	var out []*pb.WordworksServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.WordworksServerMessage))
		}
	}
	return out
}

// find is the first message among ms that pick accepts, or nil.
func find(ms []*pb.WordworksServerMessage, pick func(*pb.WordworksServerMessage) bool) *pb.WordworksServerMessage {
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

// warmupText is a valid warm-up answer that says whose it is in every word,
// so a test can tell whose words ended up where.
func warmupText(player string, index int) string {
	return fmt.Sprintf("%sa %sb %sc %sd %se %sf", player, player, player, player, player, player) + fmt.Sprintf(" n%d", index)
}

// warmupAll has every player still here answer every icebreaker they have
// not.
func warmupAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		for i := range st.warmups[p] {
			if _, done := st.responses[responseKey{p, i}]; !done {
				st, _ = act(t, g, st, p, warmupMsg(i, warmupText(p, i)))
			}
		}
	}
	return st
}

// firstWords is the first n of a player's pool tiles that are still
// available, skipping helpers.
func firstWords(st *state, player string, n int) []string {
	var out []string
	for _, id := range st.pools[player] {
		if len(out) == n {
			break
		}
		if !st.spent[spentKey{player, id}] {
			out = append(out, id)
		}
	}
	return out
}

// answerAll has every player still here with a pool submit an answer of
// their first three available tiles.
func answerAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		if _, done := st.answers[p]; !done && st.hasPool(p) {
			st, _ = act(t, g, st, p, answerMsg(firstWords(st, p, 3)...))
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

// firstOther votes for the first answer shown that the voter did not write.
func firstOther(st *state, voter string) string {
	for _, author := range st.order {
		if author != voter {
			return st.answers[author].letter
		}
	}
	return ""
}

// letterOf is the letter of a player's answer.
func letterOf(st *state, author string) string {
	return st.answers[author].letter
}

// toAnswer moves a match from a round's intro through its warm-up, everyone
// answering, to the first prompt's answer phase.
func toAnswer(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	if st.phase != phaseIntro {
		t.Fatalf("toAnswer starts at an intro, not %s", st.phase)
	}
	st, _ = expire(t, g, st) // → warmup
	st = warmupAll(t, g, st)
	st, _ = expire(t, g, st) // the settle clock → pool
	st, _ = expire(t, g, st) // → answer
	if st.phase != phaseAnswer {
		t.Fatalf("reached %s, not answer", st.phase)
	}
	return st
}

// playPrompt plays the prompt st is answering, everyone doing everything, up
// to its results.
func playPrompt(t *testing.T, g *Game, st *state, vote func(*state, string) string) *state {
	t.Helper()
	st = answerAll(t, g, st)
	st, _ = expire(t, g, st) // the settle clock → vote
	st = voteAll(t, g, st, vote)
	st, _ = expire(t, g, st) // → results
	if st.phase != phaseResults {
		t.Fatalf("prompt ended in %s", st.phase)
	}
	return st
}

// playRound plays the round st is at the intro of, up to its standings.
func playRound(t *testing.T, g *Game, st *state, vote func(*state, string) string) *state {
	t.Helper()
	st = toAnswer(t, g, st)
	for {
		st = playPrompt(t, g, st, vote)
		st, _ = expire(t, g, st) // → the next prompt, or standings
		if st.phase == phaseStandings {
			return st
		}
	}
}

// texts is the text of these tiles.
func texts(st *state, ids []string) string {
	return strings.Join(st.tileTexts(ids), " ")
}
