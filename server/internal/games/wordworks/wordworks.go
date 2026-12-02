package wordworks

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is WordWorks. It holds no match state of its own (a match lives in
// the game.State the room carries between calls), only how every match is
// set up. One Game serves every room at once, from many goroutines, so
// nothing here may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns WordWorks with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a match with these players, in this order, and announces round
// one. options is the proto3-JSON of a StartOptions; empty means defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("wordworks needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("wordworks takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("wordworks: bad start options: %w", err)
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
		opts:    readOptions(&opts),
		times:   g.times,
		locale:  game.MatchLocale(players, locales),
		seed:    g.seed(),
		asked:   make(map[string]bool),
	}
	st := seedState.startRound(0)
	return st, enter(st), nil
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("wordworks: unexpected state type %T", current)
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

	var msg pb.WordworksClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("wordworks: bad client message: %w", err)
	}

	// A type switch: msg.GetBody() returns an interface, and each case both
	// checks which concrete message it holds and hands it over as `body` with
	// that type. The TypeScript equivalent is narrowing on body.case.
	switch body := msg.GetBody().(type) {
	case *pb.WordworksClientMessage_SubmitWarmup:
		return advanceWarmup(st, ev.PlayerID, int(body.SubmitWarmup.GetIndex()), body.SubmitWarmup.GetText())
	case *pb.WordworksClientMessage_SaveDraft:
		return advanceDraft(st, ev.PlayerID, body.SaveDraft.GetTileIds())
	case *pb.WordworksClientMessage_SubmitAnswer:
		return advanceAnswer(st, ev.PlayerID, body.SubmitAnswer.GetTileIds())
	case *pb.WordworksClientMessage_CastVote:
		return advanceVote(st, ev.PlayerID, body.CastVote.GetAnswerId())
	case *pb.WordworksClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.WordworksClientMessage_HostPause:
		return hostOnly(ev, st, advancePause)
	case *pb.WordworksClientMessage_HostResume:
		return hostOnly(ev, st, advanceResume)
	case *pb.WordworksClientMessage_HostRestartRound:
		return hostOnly(ev, st, advanceRestart)
	case *pb.WordworksClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.WordworksClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("wordworks: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
// This is the check that makes "you can't vote during the warm-up" true no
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
// freezes the round for everyone, so nobody can finish early under it.
func running(st *state) error {
	if st.paused {
		return game.Reject(codePaused, "the clock is paused")
	}
	return nil
}

// advanceWarmup takes one warm-up answer. Each icebreaker is answered once: a
// second answer, or the same one sent twice, is refused.
func advanceWarmup(st *state, playerID string, index int, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseWarmup); err != nil {
		return st, nil, err
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	if index < 0 || index >= len(st.warmups[playerID]) {
		return st, nil, game.Reject(codeNoSuchPrompt, "%s has no icebreaker %d", playerID, index)
	}
	key := responseKey{playerID, index}
	if _, done := st.responses[key]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already answered icebreaker %d", playerID, index)
	}
	text := game.CleanText(raw)
	if err := checkWarmup(text, st.opts.minWords); err != nil {
		return st, nil, err
	}

	next := st.clone()
	next.responses[key] = text
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourResponse(index, text)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// checkWarmup returns a *game.Rejected if a warm-up answer is empty, too
// long, or has too few or too many words. text must already have been through
// game.CleanText.
func checkWarmup(text string, minWords int) error {
	if text == "" {
		return game.Reject(codeTextEmpty, "the answer is empty")
	}
	if utf8.RuneCountInString(text) > maxWarmupLength {
		return game.Reject(codeTextTooLong, "the answer is over %d characters", maxWarmupLength)
	}
	switch n := countWords(text); {
	case n < minWords:
		return game.Reject(codeTooFewWords, "%d words, needs %d", n, minWords)
	case n > maxWarmupWords:
		return game.Reject(codeTooManyWords, "%d words, the most is %d", n, maxWarmupWords)
	}
	return nil
}

// checkTiles returns a *game.Rejected if these tile ids are not an answer
// this player can build: too many, one used twice, one not in their pool (or
// already spent), or too many helpers. final adds the checks that only a
// finished answer has to pass: long enough, and not helpers alone. A draft
// may be short; it may not be impossible.
func (s *state) checkTiles(player string, ids []string, final bool) error {
	if len(ids) > s.opts.maxTiles {
		return game.Reject(codeTooManyTiles, "%d tiles, the most is %d", len(ids), s.opts.maxTiles)
	}
	seen := make(map[string]bool, len(ids))
	helpers, words := 0, 0
	for _, id := range ids {
		if seen[id] {
			return game.Reject(codeDuplicateTile, "tile %s is used twice", id)
		}
		seen[id] = true
		if slices.Contains(s.helpers, id) {
			helpers++
			continue
		}
		if !slices.Contains(s.pools[player], id) {
			return game.Reject(codeNotYourTile, "%s was not dealt tile %s", player, id)
		}
		if s.spent[spentKey{player, id}] {
			return game.Reject(codeTileSpent, "%s already used tile %s this round", player, id)
		}
		words++
	}
	if helpers > maxHelpers {
		return game.Reject(codeTooManyHelpers, "%d helper tiles, the most is %d", helpers, maxHelpers)
	}
	if final {
		if len(ids) < s.opts.minTiles {
			return game.Reject(codeTooFewTiles, "%d tiles, needs %d", len(ids), s.opts.minTiles)
		}
		if words == 0 {
			return game.Reject(codeOnlyHelpers, "an answer needs at least one real word")
		}
	}
	return nil
}

// answering refuses a draft or answer from a player who cannot build one now.
func answering(st *state, playerID string) error {
	if err := inPhase(st, playerID, phaseAnswer); err != nil {
		return err
	}
	if !st.hasPool(playerID) {
		return game.Reject(codeNotPlaying, "%s was dealt no tiles", playerID)
	}
	if _, done := st.answers[playerID]; done {
		return game.Reject(codeAlreadyDone, "%s has already answered", playerID)
	}
	return nil
}

// advanceDraft saves the answer a player is building, as it stands. It is
// told back to them alone, so a phone that reloads can pick up where it was,
// and it is what gets submitted for them if the clock runs out. A save is not
// progress anyone waits on, so the phase clock is left running.
func advanceDraft(st *state, playerID string, ids []string) (game.State, []game.Effect, error) {
	if err := answering(st, playerID); err != nil {
		return st, nil, err
	}
	if err := st.checkTiles(playerID, ids, false); err != nil {
		return st, nil, err
	}
	next := st.clone()
	next.drafts[playerID] = slices.Clone(ids)
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourDraft(next.drafts[playerID])},
		game.KeepTimer{},
	}, nil
}

// advanceAnswer takes a player's finished answer. One each: it cannot be
// changed once sent.
func advanceAnswer(st *state, playerID string, ids []string) (game.State, []game.Effect, error) {
	if err := answering(st, playerID); err != nil {
		return st, nil, err
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	if err := st.checkTiles(playerID, ids, true); err != nil {
		return st, nil, err
	}
	next := st.clone()
	a := next.newAnswer(playerID, ids, false)
	next.answers[playerID] = a
	return next, []game.Effect{
		game.Send{To: []string{playerID}, Msg: yourAnswer(a)},
		game.Send{Msg: phaseProgress(next)},
		keepOrSettle(next),
	}, nil
}

// advanceVote takes one vote. Anyone who was here when voting opened may
// vote, for any answer but their own. A vote is final unless the host allowed
// changes; voting again for the same answer is refused either way, so a
// resend after a dropped connection is harmless.
func advanceVote(st *state, playerID, letter string) (game.State, []game.Effect, error) {
	if st.phase != phaseVote {
		return st, nil, game.Reject(codeTooLate, "no vote is open (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) || !slices.Contains(st.voters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s has no vote here", playerID)
	}
	if err := running(st); err != nil {
		return st, nil, err
	}
	prev, voted := st.votes[playerID]
	if voted && (!st.opts.voteChanges || prev == letter) {
		return st, nil, game.Reject(codeAlreadyVoted, "%s has already voted", playerID)
	}
	a, ok := st.answerByLetter(letter)
	if !ok {
		return st, nil, game.Reject(codeNoSuchAnswer, "%q is not an answer to this prompt", letter)
	}
	if a.author == playerID {
		return st, nil, game.Reject(codeOwnAnswer, "%s wrote answer %s", playerID, letter)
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
// of it, and the host may be a main screen the game has no seat for.
func hostOnly(ev game.Event, st *state, do func(*state) (game.State, []game.Effect, error)) (game.State, []game.Effect, error) {
	if !ev.FromHost {
		return st, nil, game.Reject(codeNotHost, "%s is not the host", ev.PlayerID)
	}
	return do(st)
}

// notOver refuses a host control once the match has ended.
func notOver(st *state) error {
	if st.phase == phaseFinal {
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

// advanceRestart throws the current round away and starts it again: its
// points are taken back out of the ledger, its answers out of the history,
// and it gets fresh warm-ups and prompts. Rounds already finished stand.
func advanceRestart(st *state) (game.State, []game.Effect, error) {
	if err := notOver(st); err != nil {
		return st, nil, err
	}
	next := st.clone()
	next.ledger = slices.DeleteFunc(next.ledger, func(l line) bool { return l.round == st.round })
	next.history = slices.DeleteFunc(next.history, func(a answer) bool { return a.round == st.round })
	next.restarts++
	fresh := next.startRound(st.round)
	fresh.roundRestarts = st.roundRestarts + 1
	return fresh, enter(fresh), nil
}

// advanceEnd stops the match and shows the final screen.
func advanceEnd(st *state) (game.State, []game.Effect, error) {
	if err := notOver(st); err != nil {
		return st, nil, err
	}
	return endEarly(st)
}

// endEarly goes to the final screen before the match has run its course. A
// prompt in progress is dropped unscored; the prompts already scored stand.
func endEarly(st *state) (game.State, []game.Effect, error) {
	next := st.clone()
	next.endedEarly = true
	next.paused = false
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
