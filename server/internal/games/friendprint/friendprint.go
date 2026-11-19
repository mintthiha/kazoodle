package friendprint

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is Friendprint. It holds no match state of its own — a match lives in
// the game.State the room carries between calls — only how every match is set
// up. One Game serves every room at once, from many goroutines, so nothing
// here may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns Friendprint with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a match with these players, in this order, and opens round
// one's theme vote. options is the proto3-JSON of a StartOptions; empty means
// defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("friendprint needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("friendprint takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("friendprint: bad start options: %w", err)
		}
	}

	roster := make([]string, len(players))
	for i, p := range players {
		roster[i] = p.ID
	}

	// A seed state with only the match-level fields; startRound fills in the
	// rest, so the first round begins exactly like every later one.
	seedState := &state{
		roster:     roster,
		present:    roster,
		opts:       readOptions(&opts),
		times:      g.times,
		locale:     game.MatchLocale(players, locales),
		seed:       g.seed(),
		usedThemes: make(map[string]bool),
		banked:     make(map[string]int),
	}
	st := seedState.startRound(0)
	return st, enter(st), nil
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("friendprint: unexpected state type %T", current)
	}

	if ev.IsTimer() {
		if ev.Timer.Tag != st.tag() {
			// A clock from a phase already over. Leave the current one be.
			return st, []game.Effect{game.KeepTimer{}}, nil
		}
		next, effects := endPhase(st)
		return next, effects, nil
	}

	var msg pb.FriendprintClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("friendprint: bad client message: %w", err)
	}

	// A type switch: msg.GetBody() returns an interface, and each case both
	// checks which concrete message it holds and hands it over as `body` with
	// that type. The TypeScript equivalent is narrowing on body.case.
	switch body := msg.GetBody().(type) {
	case *pb.FriendprintClientMessage_VoteTheme:
		return advanceThemeVote(st, ev.PlayerID, body.VoteTheme.GetThemeId())
	case *pb.FriendprintClientMessage_SaveBallot:
		return advanceSave(st, ev.PlayerID, body.SaveBallot.GetAssignments())
	case *pb.FriendprintClientMessage_LockIn:
		return advanceLock(st, ev.PlayerID)
	case *pb.FriendprintClientMessage_SubmitDefence:
		return advanceDefence(st, ev.PlayerID, body.SubmitDefence.GetWord())
	case *pb.FriendprintClientMessage_VoteTie:
		return advanceTieVote(st, ev.PlayerID, body.VoteTie.GetPlayerId())
	case *pb.FriendprintClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.FriendprintClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.FriendprintClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("friendprint: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
// This is the check that makes "no ballots after the reveal has started" true
// no matter what a client sends.
func inPhase(st *state, playerID string, want phase) error {
	if st.phase != want {
		return game.Reject(codeTooLate, "that is over (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) {
		return game.Reject(codeNotPlaying, "%s is not playing this match", playerID)
	}
	return nil
}

// advanceThemeVote takes one vote for a theme on offer. One each.
func advanceThemeVote(st *state, playerID, themeID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseTheme); err != nil {
		return st, nil, err
	}
	if _, done := st.themeVotes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already voted for a theme", playerID)
	}
	if !slices.Contains(st.offers, themeID) {
		return st, nil, game.Reject(codeNoSuchTheme, "%q is not on offer", themeID)
	}

	next := st.clone()
	next.themeVotes[playerID] = themeID
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourThemeVote(themeID)},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceSave stores a player's ballot as it stands, replacing whatever was
// stored. The ballot may be incomplete but must already be one-to-one. The
// player is told what the server now holds; nobody else is told anything,
// since a ballot in progress is nobody else's business.
func advanceSave(st *state, playerID string, assignments map[string]string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseAssign); err != nil {
		return st, nil, err
	}
	if st.locked[playerID] {
		return st, nil, game.Reject(codeBallotLocked, "%s has locked their ballot", playerID)
	}

	// Copy rather than keep the map the message was decoded into, dropping
	// roles left blank. The stored map is never written into again.
	ballot := make(map[string]string, len(assignments))
	for roleID, target := range assignments {
		if target != "" {
			ballot[roleID] = target
		}
	}
	if err := checkBallot(ballot, st.roles, st.cast); err != nil {
		return st, nil, err
	}

	next := st.clone()
	next.ballots[playerID] = ballot
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourBallot(next, playerID)},
		// A save is not progress anyone waits on, so the phase clock is
		// simply left running.
		game.KeepTimer{},
	}, nil
}

// advanceLock locks a player's saved ballot. It must match every role; after
// this it cannot change.
func advanceLock(st *state, playerID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseAssign); err != nil {
		return st, nil, err
	}
	if st.locked[playerID] {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already locked their ballot", playerID)
	}
	if !isComplete(st.ballots[playerID], st.roles) {
		return st, nil, game.Reject(codeIncomplete, "%s has roles left to match", playerID)
	}

	next := st.clone()
	next.locked[playerID] = true
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourBallot(next, playerID)},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceDefence takes a tied player's one word. One each per tie-break.
func advanceDefence(st *state, playerID, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseDefence); err != nil {
		return st, nil, err
	}
	if !slices.Contains(st.tie.candidates, playerID) {
		return st, nil, game.Reject(codeNotCandidate, "%s is not in this tie-break", playerID)
	}
	if _, done := st.tie.words[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already defended themselves", playerID)
	}
	word := game.CleanText(raw)
	if err := checkWord(word); err != nil {
		return st, nil, err
	}

	next := st.clone()
	next.tie.words[playerID] = word
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourDefence(word)},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceTieVote takes one tie-break vote, for one of the tied players and
// never for yourself.
func advanceTieVote(st *state, playerID, target string) (game.State, []game.Effect, error) {
	if st.phase != phaseTieVote {
		return st, nil, game.Reject(codeTooLate, "no tie-break vote is open (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) || !slices.Contains(st.tie.voters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s has no vote in this tie-break", playerID)
	}
	if _, done := st.tie.votes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already voted", playerID)
	}
	if !slices.Contains(st.tie.candidates, target) {
		return st, nil, game.Reject(codeNoSuchCandidate, "%q is not in this tie-break", target)
	}
	if target == playerID {
		return st, nil, game.Reject(codeOwnVote, "%s voted for themselves", playerID)
	}

	next := st.clone()
	next.tie.votes[playerID] = target
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourTieVote(target)},
		game.Send{Msg: progress(next)},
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
// Roles already revealed keep their points and count towards titles; the
// rest of the round in progress is dropped.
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
