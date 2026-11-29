package encore

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

func newTestGame() *Game {
	return &Game{seed: func() uint64 { return 42 }, times: defaultTimings}
}

// testNames are the names players join with, by seat: p1 is Maya, p2 Leo,
// and so on. Bryn, ninth, has no vowel a recast could change.
var testNames = []string{"Maya", "Leo", "Ana", "Kim", "Tom", "Zoe", "Sam", "Eve", "Bryn"}

func players(n int) []game.Player {
	out := make([]game.Player, n)
	for i := range out {
		name := fmt.Sprintf("Guest %d", i+1)
		if i < len(testNames) {
			name = testNames[i]
		}
		out[i] = game.Player{ID: fmt.Sprintf("p%d", i+1), Locale: "en", Name: name}
	}
	return out
}

// start opens a season of n players with these options ("" for defaults).
func start(t *testing.T, n int, options string) (*Game, *state, []game.Effect) {
	t.Helper()
	g := newTestGame()
	var opts []byte
	if options != "" {
		opts = []byte(options)
	}
	st, effects, err := g.Init(players(n), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	return g, st.(*state), effects
}

// begin opens a season of n players and lets casting and the cast reveal
// run out, so it stands at round one's intro with everyone cast by default.
func begin(t *testing.T, n int) (*Game, *state) {
	t.Helper()
	g, st, _ := start(t, n, "")
	st, _ = expire(t, g, st) // → cast
	st, _ = expire(t, g, st) // → intro
	if st.phase != phaseIntro {
		t.Fatalf("begin got to %s", st.phase)
	}
	return g, st
}

func encode(t *testing.T, msg *pb.EncoreClientMessage) []byte {
	t.Helper()
	b, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func profileMsg(tag, look string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_SetProfile{SetProfile: &pb.SetProfile{Tag: tag, LookId: look}}}
}

func answerMsg(text string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_SubmitAnswer{SubmitAnswer: &pb.SubmitAnswer{Text: text}}}
}

// accuseMsg is an accusation-round answer: text, aimed at target.
func accuseMsg(text, target string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_SubmitAnswer{SubmitAnswer: &pb.SubmitAnswer{Text: text, TargetId: target}}}
}

func finaleMsg(target string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_VoteFinale{VoteFinale: &pb.VoteFinale{PlayerId: target}}}
}

func speechMsg(text string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_SubmitSpeech{SubmitSpeech: &pb.SubmitSpeech{Text: text}}}
}

func voteMsg(answerID string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_VoteAnswer{VoteAnswer: &pb.VoteAnswer{AnswerId: answerID}}}
}

func useMsg(target string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_UseAdvantage{UseAdvantage: &pb.UseAdvantage{TargetId: target}}}
}

func elimMsg(target string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_VoteEliminate{VoteEliminate: &pb.VoteEliminate{PlayerId: target}}}
}

func goodbyeMsg(text string) *pb.EncoreClientMessage {
	return &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_SubmitGoodbye{SubmitGoodbye: &pb.SubmitGoodbye{Text: text}}}
}

var (
	nextMsg   = &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_HostNext{HostNext: &pb.HostNext{}}}
	endMsg    = &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_HostEnd{HostEnd: &pb.HostEnd{}}}
	finishMsg = &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_Finish{Finish: &pb.Finish{}}}
	swapMsg   = &pb.EncoreClientMessage{Body: &pb.EncoreClientMessage_HostNewPrompt{HostNewPrompt: &pb.HostNewPrompt{}}}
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
func act(t *testing.T, g *Game, st *state, playerID string, msg *pb.EncoreClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: playerID, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("%s: %v", playerID, err)
	}
	return next.(*state), effects
}

// host sends a host control from a main screen that has no seat.
func host(t *testing.T, g *Game, st *state, msg *pb.EncoreClientMessage) (*state, []game.Effect) {
	t.Helper()
	next, effects, err := g.Advance(st, game.Event{PlayerID: "screen", FromHost: true, Data: encode(t, msg)})
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	return next.(*state), effects
}

// refused sends one player's message, expects it refused with code, and
// checks nothing changed.
func refused(t *testing.T, g *Game, st *state, playerID string, msg *pb.EncoreClientMessage, code string) {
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

// sent is the messages among effects addressed to `to` ("" for broadcasts).
func sent(effects []game.Effect, to string) []*pb.EncoreServerMessage {
	var out []*pb.EncoreServerMessage
	for _, e := range effects {
		s, ok := e.(game.Send)
		if !ok {
			continue
		}
		if (to == "" && len(s.To) == 0) || (len(s.To) == 1 && s.To[0] == to) {
			out = append(out, s.Msg.(*pb.EncoreServerMessage))
		}
	}
	return out
}

// first is the first message in msgs that pick accepts, or nil.
func first(msgs []*pb.EncoreServerMessage, pick func(*pb.EncoreServerMessage) bool) *pb.EncoreServerMessage {
	for _, m := range msgs {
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

// answerOf is the id of the answer author wrote this round.
func answerOf(t *testing.T, st *state, author string) string {
	t.Helper()
	for _, a := range st.answers {
		if a.author == author {
			return a.id
		}
	}
	t.Fatalf("%s has no answer", author)
	return ""
}

// playChallenge plays a round from its intro to its result: texts are the
// answers (player → words; leave someone out and they don't answer), and
// picks the challenge votes (voter → the author they vote for).
func playChallenge(t *testing.T, g *Game, st *state, texts, picks map[string]string) (*state, []game.Effect) {
	t.Helper()
	if st.phase != phaseIntro {
		t.Fatalf("challenge starts at an intro, not %s", st.phase)
	}
	st, _ = expire(t, g, st) // → write
	for _, id := range st.players {
		if text, ok := texts[id]; ok {
			st, _ = act(t, g, st, id, answerMsg(text))
		}
	}
	st, _ = expire(t, g, st) // → answers
	if st.voteSkipped {
		return expire(t, g, st) // → result
	}
	st, _ = expire(t, g, st) // → vote
	for _, voter := range st.players {
		if author, ok := picks[voter]; ok {
			st, _ = act(t, g, st, voter, voteMsg(answerOf(t, st, author)))
		}
	}
	return expire(t, g, st) // → result
}

// everyone writes "<id> writes"; nobody votes.
func allWrite(st *state) map[string]string {
	out := make(map[string]string)
	for _, id := range st.players {
		out[id] = id + " writes"
	}
	return out
}

// toElimVote moves on from the result (and an advantage phase nobody acts
// in) to the elimination vote.
func toElimVote(t *testing.T, g *Game, st *state) (*state, []game.Effect) {
	t.Helper()
	var effects []game.Effect
	for st.phase != phaseElimVote {
		st, effects = expire(t, g, st)
	}
	return st, effects
}

// elimVotes casts these elimination votes (voter → target) and closes the
// vote.
func elimVotes(t *testing.T, g *Game, st *state, votes map[string]string) (*state, []game.Effect) {
	t.Helper()
	for _, voter := range st.players {
		if target, ok := votes[voter]; ok {
			st, _ = act(t, g, st, voter, elimMsg(target))
		}
	}
	return expire(t, g, st)
}

// recorder keeps every effect a run produced, for checks across a season.
type recorder struct {
	effects []game.Effect
}

func (r *recorder) add(effects []game.Effect) { r.effects = append(r.effects, effects...) }

// autoplay runs st forward until it reaches phase until (or the final
// screen), every player doing the obvious thing in each phase: casting a
// profile, answering, voting for the first answer they may, aiming an
// advantage at the first person they may, and voting out the first
// candidate who is not themselves. In the accusation round each accuses the
// first other player; in the finale each votes for the first other player.
func autoplay(t *testing.T, g *Game, st *state, until phase, rec *recorder) *state {
	t.Helper()
	var effects []game.Effect
	step := func(id string, msg *pb.EncoreClientMessage) {
		st, effects = act(t, g, st, id, msg)
		rec.add(effects)
	}
	for range 1000 {
		if st.phase == until || st.phase == phaseFinal {
			return st
		}
		switch st.phase {
		case phaseCasting:
			for i, id := range st.present {
				step(id, profileMsg(fmt.Sprintf("Detail %d", i), content.Looks[i%len(content.Looks)].ID))
			}
		case phaseWrite:
			for _, id := range intersect(st.players, st.present) {
				if st.accusation() {
					step(id, accuseMsg(id+" accuses", firstOther(st.present, id)))
				} else {
					step(id, answerMsg(id+" writes something funny"))
				}
			}
		case phaseVote:
			for _, id := range intersect(st.voters, st.present) {
				step(id, voteMsg(votableFor(st.answers, id)[0]))
			}
		case phaseAdvantage:
			for _, id := range st.holderOrder() {
				i := slices.IndexFunc(st.present, func(p string) bool { return canTarget(st.advantage(), id, p, st.present) })
				if i >= 0 {
					step(id, useMsg(st.present[i]))
				}
			}
		case phaseElimVote:
			for _, id := range intersect(st.elimVoters, st.present) {
				i := slices.IndexFunc(st.candidates, func(c string) bool { return c != id && st.isPresent(c) })
				if i >= 0 {
					step(id, elimMsg(st.candidates[i]))
				}
			}
		case phaseGoodbye:
			step(st.eliminated, goodbyeMsg("I'll be back"))
		case phaseFinaleVote:
			for _, id := range st.present {
				step(id, finaleMsg(firstOther(st.present, id)))
			}
		}
		st, effects = expire(t, g, st)
		rec.add(effects)
	}
	t.Fatalf("never reached %s; stuck in %s", until, st.phase)
	return st
}

// firstOther is the first id in ids that is not id.
func firstOther(ids []string, id string) string {
	for _, x := range ids {
		if x != id {
			return x
		}
	}
	return ""
}

// scoreNewsFor is every YourScore among effects sent to id, in order.
func scoreNewsFor(effects []game.Effect, id string) []*pb.YourScore {
	var out []*pb.YourScore
	for _, m := range sent(effects, id) {
		if ys := m.GetYourScore(); ys != nil {
			out = append(out, ys)
		}
	}
	return out
}
