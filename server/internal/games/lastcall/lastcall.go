package lastcall

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is Last Call. It holds no match state of its own (a match lives in the
// game.State the room carries between calls), only how every match is set up.
// One Game serves every room at once, from many goroutines, so nothing here
// may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns Last Call with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a match with these players, all of them alive. options is the
// proto3-JSON of a StartOptions; empty means defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("lastcall needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("lastcall takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("lastcall: bad start options: %w", err)
		}
	}

	st := &state{
		roster:  make([]string, len(players)),
		opts:    readOptions(&opts),
		times:   g.times,
		locale:  game.MatchLocale(players, locales),
		seed:    g.seed(),
		players: make(map[string]player, len(players)),
		phase:   phaseIntro,
		asked:   make(map[string]bool),
	}
	for i, p := range players {
		st.roster[i] = p.ID
		st.players[p.ID] = player{order: i, alive: true}
	}
	st.present = st.roster
	return st, enter(st), nil
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("lastcall: unexpected state type %T", current)
	}
	next, effects, err := advance(st.at(ev.Now), ev)
	if err != nil {
		// A refusal changes nothing, not even the time the state last saw.
		return current, nil, err
	}
	return next, effects, nil
}

// advance is Advance once the state knows what time it is.
func advance(st *state, ev game.Event) (game.State, []game.Effect, error) {
	if ev.IsTimer() {
		if st.paused || ev.Timer.Tag != st.tag() {
			// A clock from a phase already over, or from before a pause.
			// Leave the current one be.
			return st, []game.Effect{game.KeepTimer{}}, nil
		}
		next, effects := endPhase(st)
		return next, effects, nil
	}

	var msg pb.LastcallClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("lastcall: bad client message: %w", err)
	}

	// A type switch: msg.GetBody() returns an interface, and each case both
	// checks which concrete message it holds and hands it over as `body` with
	// that type. The TypeScript equivalent is narrowing on body.case.
	switch body := msg.GetBody().(type) {
	case *pb.LastcallClientMessage_PickAnswer:
		return advancePick(st, ev.PlayerID, int(body.PickAnswer.GetAnswer()))
	case *pb.LastcallClientMessage_FloorMove:
		return advanceFloor(st, ev.PlayerID, body.FloorMove)
	case *pb.LastcallClientMessage_SubmitSelection:
		return advanceSelection(st, ev.PlayerID, body.SubmitSelection.GetSelected())
	case *pb.LastcallClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.LastcallClientMessage_HostPause:
		return hostOnly(ev, st, advancePause)
	case *pb.LastcallClientMessage_HostResume:
		return hostOnly(ev, st, advanceResume)
	case *pb.LastcallClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.LastcallClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("lastcall: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
// This is the check that makes "you can't drink during the question" true no
// matter what a client sends.
func inPhase(st *state, playerID string, want phase) error {
	if st.phase != want {
		return game.Reject(codeTooLate, "that is over (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) {
		return game.Reject(codeNotPlaying, "%s is not playing this match", playerID)
	}
	return nil
}

// running refuses a submission while the host has the clock stopped. A pause
// freezes the show for everyone, so nobody can finish early under it.
func running(st *state) error {
	if st.paused {
		return game.Reject(codePaused, "the clock is paused")
	}
	return nil
}

// advancePick takes one answer to the trivia question, from the living and
// ghosts alike. The first one stands: a second, or the same one sent twice, is
// refused.
func advancePick(st *state, id string, answer int) (game.State, []game.Effect, error) {
	if err := inPhase(st, id, phaseQuestion); err != nil {
		return st, nil, err
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	if st.finished(id) {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already answered", id)
	}
	if answer < 0 || answer >= len(st.question.answers) {
		return st, nil, game.Reject(codeBadMove, "there is no answer %d", answer)
	}
	next := st.clone()
	next.picks[id] = answer
	return next, []game.Effect{
		game.Send{To: []string{id}, Msg: yourPick(answer)},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceSelection takes a runner's options for the turn: the ones they say
// belong. None at all is an answer too.
func advanceSelection(st *state, id string, selected []int32) (game.State, []game.Effect, error) {
	if err := inPhase(st, id, phaseEscape); err != nil {
		return st, nil, err
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	if !st.run.running(id) {
		return st, nil, game.Reject(codeNotYours, "%s is out of the race", id)
	}
	if st.finished(id) {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already answered", id)
	}
	seen := make(map[int32]bool)
	for _, i := range selected {
		if i < 0 || int(i) >= st.run.optionsFor(id) || seen[i] {
			return st, nil, game.Reject(codeBadMove, "option %d is not one of %s's, or is there twice", i, id)
		}
		seen[i] = true
	}
	next := st.clone()
	next.run.picks[id] = slices.Clone(selected)
	return next, []game.Effect{
		game.Send{To: []string{id}, Msg: yourSelection(selected)},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// hostOnly runs a host control, or refuses it for anyone else. The room says
// who the host is (game.Event.FromHost), so the game never keeps its own idea
// of it, and the host may be a main screen the game has no seat for.
func hostOnly(ev game.Event, st *state, do func(*state) (game.State, []game.Effect, error)) (game.State, []game.Effect, error) {
	if !ev.FromHost {
		return st, nil, game.Reject(codeNotHost, "%s is not the host", ev.PlayerID)
	}
	return do(st)
}

// notOver refuses a host control once the match has ended.
func notOver(st *state) error {
	if st.phase == phaseOver {
		return game.Reject(codeMatchOver, "the match is over")
	}
	return nil
}

// advanceNext ends the current phase now, as if its clock had run out. It
// works while paused too: skipping on is the host's way past a pause.
func advanceNext(st *state) (game.State, []game.Effect, error) {
	if err := notOver(st); err != nil {
		return st, nil, err
	}
	next, effects := endPhase(st)
	return next, effects, nil
}

// advancePause stops the clock and remembers what was left on it. Saying
// nothing about the timer is what stops it: the room cancels its clock after
// any event whose effects neither arm a new one nor keep the old one.
func advancePause(st *state) (game.State, []game.Effect, error) {
	if err := notOver(st); err != nil {
		return st, nil, err
	}
	if st.paused {
		return st, nil, game.Reject(codeAlreadyPaused, "the clock is already paused")
	}
	next := st.clone()
	next.paused = true
	next.left = st.remaining()
	next.deadline = time.Time{}
	return next, []game.Effect{game.Send{Msg: paused(next.left)}}, nil
}

// advanceResume starts the clock again with what was left, never less than a
// second. If everyone finished while it was stopped, the phase settles
// instead.
func advanceResume(st *state) (game.State, []game.Effect, error) {
	if !st.paused {
		return st, nil, game.Reject(codeNotPaused, "the clock is not paused")
	}
	next := st.clone()
	next.paused = false
	next.resumes++
	left := max(st.left, time.Second)
	next.left = 0
	clock := next.arm(left)
	if next.allDone() {
		clock = next.arm(next.times.settle)
	}
	return next, []game.Effect{game.Send{Msg: resumed(left)}, clock}, nil
}

// advanceEnd stops the match and shows the final screen.
func advanceEnd(st *state) (game.State, []game.Effect, error) {
	if err := notOver(st); err != nil {
		return st, nil, err
	}
	return endEarly(st.clone())
}

// endEarly goes to the final screen from wherever the match is. Nobody wins,
// unless someone here already had: they got out, and the host skipped the rest
// of the results. next must be a state the caller owns.
func endEarly(next *state) (game.State, []game.Effect, error) {
	if next.winner == "" || !next.isPresent(next.winner) {
		next.winner, next.ending = "", pb.Ending_ENDING_EARLY
	}
	next.paused = false
	next.phase = phaseOver
	return next, enter(next), nil
}

// advanceFinish closes the final screen and sends everyone to the lobby.
func advanceFinish(st *state) (game.State, []game.Effect, error) {
	if st.phase != phaseOver {
		return st, nil, game.Reject(codeNotOver, "the match is still going")
	}
	return st, []game.Effect{game.EndGame{Reason: "finished"}}, nil
}
