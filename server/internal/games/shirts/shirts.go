package shirts

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is Shirt Showdown. It holds no match state of its own — a match lives
// in the game.State the room carries between calls — only how every match is
// set up. One Game serves every room at once, from many goroutines, so nothing
// here may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns Shirt Showdown with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a match with these players, in this order, and announces round
// one. options is the proto3-JSON of a StartOptions; empty means defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("shirts needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("shirts takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("shirts: bad start options: %w", err)
		}
	}

	roster := make([]string, len(players))
	for i, p := range players {
		roster[i] = p.ID
	}

	// A seed state with only the match-level fields; startRound fills in the
	// rest, so the first round begins exactly like every later one.
	seedState := &state{
		roster:  roster,
		present: roster,
		rounds:  roundCount(opts.GetRounds()),
		seed:    g.seed(),
		times:   g.times,
		art:     make(map[string]artCard),
		slogans: make(map[string]sloganCard),
		used:    make(map[string]bool),
	}
	st := seedState.startRound(0)
	return st, enter(st), nil
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("shirts: unexpected state type %T", current)
	}

	if ev.IsTimer() {
		if ev.Timer.Tag != st.tag() {
			// A clock from a phase already over. Leave the current one be.
			return st, []game.Effect{game.KeepTimer{}}, nil
		}
		next, effects := endPhase(st)
		return next, effects, nil
	}

	var msg pb.ShirtsClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("shirts: bad client message: %w", err)
	}

	// A type switch: msg.GetBody() returns an interface, and each case both
	// checks which concrete message it holds and hands it over as `body` with
	// that type. The TypeScript equivalent is narrowing on body.case.
	switch body := msg.GetBody().(type) {
	case *pb.ShirtsClientMessage_SubmitDrawing:
		return advanceDrawing(st, ev.PlayerID, body.SubmitDrawing)
	case *pb.ShirtsClientMessage_SubmitSlogan:
		return advanceSlogan(st, ev.PlayerID, body.SubmitSlogan)
	case *pb.ShirtsClientMessage_FinishSlogans:
		return advanceFinishSlogans(st, ev.PlayerID)
	case *pb.ShirtsClientMessage_SubmitShirt:
		return advanceShirt(st, ev.PlayerID, body.SubmitShirt)
	case *pb.ShirtsClientMessage_CastVote:
		return advanceVote(st, ev.PlayerID, body.CastVote.GetShirtId())
	case *pb.ShirtsClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.ShirtsClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.ShirtsClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("shirts: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
func inPhase(st *state, playerID string, want phase) error {
	if st.phase != want {
		return game.Reject(codeTooLate, "that is over (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) {
		return game.Reject(codeNotPlaying, "%s is not playing this match", playerID)
	}
	return nil
}

// advanceDrawing takes one of a player's drawings for this round.
func advanceDrawing(st *state, playerID string, m *pb.SubmitDrawing) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseDraw); err != nil {
		return st, nil, err
	}
	done := st.drawn[playerID]
	if done >= st.plan().drawings {
		return st, nil, game.Reject(codeAlreadyDone, "%s has handed in every drawing", playerID)
	}
	// The index is what makes a resent message harmless: drawing 2 sent twice
	// is refused the second time instead of being counted as drawing 3.
	if int(m.GetIndex()) != done {
		return st, nil, game.Reject(codeWrongIndex, "drawing %d sent, %d is due", m.GetIndex(), done)
	}
	if err := checkDrawing(m.GetDrawing()); err != nil {
		return st, nil, err
	}

	next := st.clone()
	// The message was unmarshalled fresh for this event, so nothing else
	// holds this *pb.Drawing and it is safe to keep.
	next.art[fmt.Sprintf("d%d", len(st.art)+1)] = artCard{author: playerID, drawing: m.GetDrawing()}
	next.drawn[playerID] = done + 1
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourDrawing(next, playerID, m.GetDrawing())},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceSlogan takes one of a player's slogans for this round.
func advanceSlogan(st *state, playerID string, m *pb.SubmitSlogan) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseSlogans); err != nil {
		return st, nil, err
	}
	if st.doneWrite[playerID] {
		return st, nil, game.Reject(codeAlreadyDone, "%s said they were done", playerID)
	}
	written := st.written[playerID]
	if len(written) >= st.plan().sloganMax {
		return st, nil, game.Reject(codeTooManySlogans, "%s has written %d", playerID, len(written))
	}
	if int(m.GetIndex()) != len(written) {
		return st, nil, game.Reject(codeWrongIndex, "slogan %d sent, %d is due", m.GetIndex(), len(written))
	}
	text := cleanSlogan(m.GetText())
	if err := checkSlogan(text); err != nil {
		return st, nil, err
	}

	next := st.clone()
	id := fmt.Sprintf("s%d", len(st.slogans)+1)
	next.slogans[id] = sloganCard{author: playerID, text: text}
	next.written[playerID] = append(next.written[playerID], id)
	if len(next.written[playerID]) >= st.plan().sloganMax {
		next.doneWrite[playerID] = true // nothing more they could write
	}
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourSlogan(next, playerID)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceFinishSlogans marks a player as done writing.
func advanceFinishSlogans(st *state, playerID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseSlogans); err != nil {
		return st, nil, err
	}
	if st.doneWrite[playerID] {
		return st, nil, game.Reject(codeAlreadyDone, "%s is already done", playerID)
	}
	if n := len(st.written[playerID]); n < st.plan().sloganMin {
		return st, nil, game.Reject(codeTooFewSlogans, "%s has written %d of %d", playerID, n, st.plan().sloganMin)
	}

	next := st.clone()
	next.doneWrite[playerID] = true
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourSlogan(next, playerID)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceShirt takes a player's shirt for this round. It must use a drawing
// and a slogan from their own hand, or leave one out only when the hand had
// none of that kind.
func advanceShirt(st *state, playerID string, m *pb.SubmitShirt) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseDesign); err != nil {
		return st, nil, err
	}
	if st.designDone(playerID) {
		return st, nil, game.Reject(codeAlreadyDone, "%s has no shirt left to make", playerID)
	}
	h := st.hands[playerID]
	if !fromHand(h.art, m.GetDrawingId()) || !fromHand(h.slogans, m.GetSloganId()) {
		return st, nil, game.Reject(codeNotInHand, "%s does not hold %q and %q", playerID, m.GetDrawingId(), m.GetSloganId())
	}
	layout, err := checkLayout(m.GetLayout())
	if err != nil {
		return st, nil, err
	}

	next := st.clone()
	sh := next.makeShirt(playerID, m.GetDrawingId(), m.GetSloganId(), layout)
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourShirt(next, sh)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// fromHand reports whether id is an acceptable pick from cards: one of them,
// or "" when there are none to pick.
func fromHand(cards []string, id string) bool {
	if len(cards) == 0 {
		return id == ""
	}
	return slices.Contains(cards, id)
}

// advanceVote takes one vote in the open battle. Voting for your own shirt is
// allowed: the spec says so, and with anonymous shirts nobody can tell.
func advanceVote(st *state, playerID, shirtID string) (game.State, []game.Effect, error) {
	if st.phase != phaseBattle {
		return st, nil, game.Reject(codeTooLate, "no vote is open (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) || !slices.Contains(st.voters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s has no vote here", playerID)
	}
	if _, done := st.votes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyVoted, "%s has already voted", playerID)
	}
	if shirtID != st.show.champion && shirtID != st.show.challenger() {
		return st, nil, game.Reject(codeNoSuchShirt, "%q is not in this battle", shirtID)
	}

	next := st.clone()
	next.votes[playerID] = shirtID
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourVote(shirtID)},
		game.Send{Msg: voteProgress(next)},
		keepOrSettle(next),
	}, nil
}

// hostOnly runs a host control, or refuses it for anyone else. The room says
// who the host is (game.Event.FromHost), so the game never keeps its own idea
// of it — and the host may be a main screen the game has no seat for.
func hostOnly(ev game.Event, st *state, do func(*state) (game.State, []game.Effect, error)) (game.State, []game.Effect, error) {
	if !ev.FromHost {
		return st, nil, game.Reject(codeNotHost, "%s is not the host", ev.PlayerID)
	}
	return do(st)
}

// advanceNext ends the current phase now, as if its clock had run out.
func advanceNext(st *state) (game.State, []game.Effect, error) {
	if st.phase == phaseFinal {
		return st, nil, game.Reject(codeMatchOver, "the match is over")
	}
	next, effects := endPhase(st)
	return next, effects, nil
}

// advanceEnd stops the match and shows the final screen.
func advanceEnd(st *state) (game.State, []game.Effect, error) {
	if st.phase == phaseFinal {
		return st, nil, game.Reject(codeMatchOver, "the match is already over")
	}
	return endEarly(st)
}

// endEarly goes to the final screen before the match has run its course.
func endEarly(st *state) (game.State, []game.Effect, error) {
	next := st.clone()
	next.endedEarly = true
	next.phase = phaseFinal
	return next, enter(next), nil
}

// advanceFinish closes the final screen and sends everyone to the lobby.
func advanceFinish(st *state) (game.State, []game.Effect, error) {
	if st.phase != phaseFinal {
		return st, nil, game.Reject(codeNotOver, "the match is still going")
	}
	return st, []game.Effect{game.EndGame{Reason: "finished"}}, nil
}
