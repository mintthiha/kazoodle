package shirts

import (
	"fmt"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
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

// start begins a match of n players with these options and returns its first
// state.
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

func encode(t *testing.T, msg *pb.ShirtsClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func drawMsg(index int, d *pb.Drawing) *pb.ShirtsClientMessage {
	return &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_SubmitDrawing{SubmitDrawing: &pb.SubmitDrawing{Index: int32(index), Drawing: d}}}
}

func sloganMsg(index int, text string) *pb.ShirtsClientMessage {
	return &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_SubmitSlogan{SubmitSlogan: &pb.SubmitSlogan{Index: int32(index), Text: text}}}
}

func shirtMsg(artID, sloganID string, layout *pb.Layout) *pb.ShirtsClientMessage {
	return &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_SubmitShirt{SubmitShirt: &pb.SubmitShirt{DrawingId: artID, SloganId: sloganID, Layout: layout}}}
}

func voteMsg(id string) *pb.ShirtsClientMessage {
	return &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_CastVote{CastVote: &pb.CastVote{ShirtId: id}}}
}

var (
	finishSlogansMsg = &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_FinishSlogans{FinishSlogans: &pb.FinishSlogans{}}}
	nextMsg          = &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	endMsg           = &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg        = &pb.ShirtsClientMessage{Body: &pb.ShirtsClientMessage_Finish{Finish: &pb.Finish{}}}
)

// act sends one player's message and fails the test if it is refused.
func act(t *testing.T, g *Game, st *state, playerID string, msg *pb.ShirtsClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("%s: %v", playerID, err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks the state did not change.
func refused(t *testing.T, g *Game, st *state, playerID string, msg *pb.ShirtsClientMessage, code string) {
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

// host presses Next.
func host(t *testing.T, g *Game, st *state) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", Data: encode(t, nextMsg), FromHost: true})
	if err != nil {
		t.Fatalf("HostNext: %v", err)
	}
	return next.(*state), effects
}

// scribble is a small valid drawing, different for each n.
func scribble(n int) *pb.Drawing {
	return &pb.Drawing{Strokes: []*pb.Stroke{{
		Color: inkColors[n%len(inkColors)], Width: brushWidths[n%len(brushWidths)],
		Points: []int32{int32(n % 1000), 10, 500, int32((n * 37) % 1000)},
	}}}
}

// msgs are the messages among effects addressed to `to` (nil for broadcasts).
func msgs(effects []game.Effect, to string) []*pb.ShirtsServerMessage {
	var out []*pb.ShirtsServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.ShirtsServerMessage))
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

// drawAll has every player still here hand in every drawing due.
func drawAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		for i := st.drawn[p]; i < st.plan().drawings; i++ {
			st, _ = act(t, g, st, p, drawMsg(i, scribble(len(st.art))))
		}
	}
	return st
}

// writeAll has every player still here write the minimum and say they are
// done.
func writeAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		for i := len(st.written[p]); i < st.plan().sloganMin; i++ {
			st, _ = act(t, g, st, p, sloganMsg(i, fmt.Sprintf("%s says %d", p, i)))
		}
		if !st.doneWrite[p] {
			st, _ = act(t, g, st, p, finishSlogansMsg)
		}
	}
	return st
}

// designAll has every player with cards make a shirt from their first cards.
func designAll(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	for _, p := range st.present {
		if st.designDone(p) {
			continue
		}
		h := st.hands[p]
		st, _ = act(t, g, st, p, shirtMsg(first(h.art), first(h.slogans), &pb.Layout{ShirtColor: shirtColors[2]}))
	}
	return st
}

// create plays one creation round from its intro up to the gallery (or
// whatever follows design when there are too few shirts for one).
func create(t *testing.T, g *Game, st *state) *state {
	t.Helper()
	if st.phase != phaseIntro {
		t.Fatalf("create starts at an intro, not %s", st.phase)
	}
	st, _ = expire(t, g, st)
	st = drawAll(t, g, st)
	st, _ = expire(t, g, st) // the settle clock
	st = writeAll(t, g, st)
	st, _ = expire(t, g, st)
	st = designAll(t, g, st)
	st, _ = expire(t, g, st)
	return st
}

// showdown plays a gauntlet from its gallery to its round winner, with vote
// deciding each battle's ballots: it is given the champion and challenger and
// returns the shirt id each voter picks.
func playShowdown(t *testing.T, g *Game, st *state, vote func(champion, challenger, voter string) string) *state {
	t.Helper()
	if st.phase == phaseGallery {
		st, _ = expire(t, g, st)
	}
	for st.phase == phaseBattle || st.phase == phaseBattleResult {
		if st.phase == phaseBattle {
			for _, p := range st.voters {
				if id := vote(st.show.champion, st.show.challenger(), p); id != "" {
					st, _ = act(t, g, st, p, voteMsg(id))
				}
			}
		}
		st, _ = expire(t, g, st)
	}
	if st.phase != phaseRoundWinner {
		t.Fatalf("showdown ended in %s", st.phase)
	}
	return st
}

// championWins votes every battle for the shirt on stage.
func championWins(champion, _, _ string) string { return champion }

// sameMessage reports whether two proto messages are equal, for tests that
// compare what was sent.
func sameMessage(a, b proto.Message) bool { return proto.Equal(a, b) }
