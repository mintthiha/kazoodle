package meltdown

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is Internet Meltdown. It holds no match state of its own — a match
// lives in the game.State the room carries between calls — only how every
// match is set up. One Game serves every room at once, from many goroutines,
// so nothing here may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns Internet Meltdown with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a match with these players, in this order, and announces round
// one. options is the proto3-JSON of a StartOptions; empty means defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("meltdown needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("meltdown takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("meltdown: bad start options: %w", err)
		}
	}

	roster := make([]string, len(players))
	for i, p := range players {
		roster[i] = p.ID
	}

	// A seed state with only the match-level fields; startRound fills in the
	// rest, so the first round begins exactly like every later one.
	seedState := &state{
		roster:         roster,
		present:        roster,
		opts:           readOptions(&opts),
		times:          g.times,
		locale:         game.MatchLocale(players, locales),
		seed:           g.seed(),
		askedQuestions: make(map[string]bool),
		pairs:          make(map[string]int),
		seenScenarios:  make(map[string]bool),
	}
	st := seedState.startRound(0)
	return st, enter(st), nil
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("meltdown: unexpected state type %T", current)
	}

	if ev.IsTimer() {
		if ev.Timer.Tag != st.tag() {
			// A clock from a phase already over. Leave the current one be.
			return st, []game.Effect{game.KeepTimer{}}, nil
		}
		next, effects := endPhase(st)
		return next, effects, nil
	}

	var msg pb.MeltdownClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("meltdown: bad client message: %w", err)
	}

	// A type switch: msg.GetBody() returns an interface, and each case both
	// checks which concrete message it holds and hands it over as `body` with
	// that type. The TypeScript equivalent is narrowing on body.case.
	switch body := msg.GetBody().(type) {
	case *pb.MeltdownClientMessage_SubmitAnswer:
		return advanceAnswer(st, ev.PlayerID, body.SubmitAnswer.GetText())
	case *pb.MeltdownClientMessage_PickPicture:
		return advancePick(st, ev.PlayerID, body.PickPicture.GetPictureId())
	case *pb.MeltdownClientMessage_SubmitTwist:
		return advanceTwist(st, ev.PlayerID, body.SubmitTwist.GetText())
	case *pb.MeltdownClientMessage_CastVote:
		return advanceVote(st, ev.PlayerID, body.CastVote.GetPostId())
	case *pb.MeltdownClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.MeltdownClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.MeltdownClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("meltdown: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
// This is the check that makes "you can't vote during the answers" true no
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

// advanceAnswer takes a player's answer to their question. One each: a second
// one, or the same one sent twice, is refused.
func advanceAnswer(st *state, playerID, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseAnswer); err != nil {
		return st, nil, err
	}
	if _, done := st.entries[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already answered", playerID)
	}
	text := game.CleanText(raw)
	if err := checkText(text, maxAnswerLength); err != nil {
		return st, nil, err
	}

	next := st.clone()
	next.entries[playerID] = entry{round: st.round, author: playerID, question: st.questions[playerID], answer: text}
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourAnswer(text)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advancePick takes a player's choice of picture. It must be one they were
// offered.
func advancePick(st *state, playerID, pictureID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phasePick); err != nil {
		return st, nil, err
	}
	if _, done := st.entries[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already picked", playerID)
	}
	if !slices.Contains(st.offers[playerID], pictureID) {
		return st, nil, game.Reject(codeNotOffered, "%s was not offered %q", playerID, pictureID)
	}

	next := st.clone()
	next.entries[playerID] = entry{round: st.round, author: playerID, picture: pictureID}
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourPick(pictureID)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceTwist takes the context a player wrote for the answer they were
// handed. The answer itself is not theirs to change, so only the twist is
// sent; it is stored on the author's entry.
func advanceTwist(st *state, playerID, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseTwist); err != nil {
		return st, nil, err
	}
	task, ok := st.taskOf(playerID)
	if !ok {
		return st, nil, game.Reject(codeNoTask, "%s was handed nothing this round", playerID)
	}
	if task.isPost() {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already sent their twist", playerID)
	}
	sc, _ := scenarioByID(task.scenario) // set by shuffle, from the list
	text := game.CleanText(raw)
	if err := checkText(text, sc.maxLength); err != nil {
		return st, nil, err
	}

	next := st.clone()
	task.twist = text
	next.entries[task.author] = task
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourTwist(text)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceVote takes one vote. Anyone who was here when voting opened may vote
// once, for any post but the one they made. Voting for the post made from
// your own answer is allowed: you did not make it, and forbidding it would
// leave a three-player table with one post each to vote for.
func advanceVote(st *state, playerID, letter string) (game.State, []game.Effect, error) {
	if st.phase != phaseVote {
		return st, nil, game.Reject(codeTooLate, "no vote is open (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) || !slices.Contains(st.voters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s has no vote here", playerID)
	}
	if _, done := st.votes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyVoted, "%s has already voted", playerID)
	}
	post, ok := st.postByLetter(letter)
	if !ok {
		return st, nil, game.Reject(codeNoSuchPost, "%q is not a post this round", letter)
	}
	if post.twister == playerID {
		return st, nil, game.Reject(codeOwnPost, "%s made post %s", playerID, letter)
	}

	next := st.clone()
	next.votes[playerID] = letter
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourVote(letter)},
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

// endEarly goes to the final screen before the match has run its course. A
// round in progress is dropped unscored; the rounds already scored stand.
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
