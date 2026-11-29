package encore

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

var unmarshal = protojson.UnmarshalOptions{DiscardUnknown: true}

// Game is Encore House. It holds no season state of its own — a season lives
// in the game.State the room carries between calls — only how every season
// is set up. One Game serves every room at once, from many goroutines, so
// nothing here may change after New.
type Game struct {
	seed  func() uint64
	times timings
}

// New returns Encore House with its default clocks, ready to register.
func New() *Game {
	return &Game{seed: rand.Uint64, times: defaultTimings}
}

// Init starts a season with these players, in this order, and opens casting.
// options is the proto3-JSON of a StartOptions; empty means defaults.
func (g *Game) Init(players []game.Player, options []byte) (game.State, []game.Effect, error) {
	if len(players) < minPlayers {
		return nil, nil, fmt.Errorf("encore needs at least %d players, got %d", minPlayers, len(players))
	}
	if len(players) > maxPlayers {
		return nil, nil, fmt.Errorf("encore takes at most %d players, got %d", maxPlayers, len(players))
	}

	var opts pb.StartOptions
	if len(options) > 0 {
		if err := unmarshal.Unmarshal(options, &opts); err != nil {
			return nil, nil, fmt.Errorf("encore: bad start options: %w", err)
		}
	}

	roster := make([]string, len(players))
	names := make(map[string]string, len(players))
	for i, p := range players {
		roster[i] = p.ID
		// The room always sends a name; the id stands in only so a stage name
		// can never be blank.
		names[p.ID] = p.Name
		if p.Name == "" {
			names[p.ID] = p.ID
		}
	}

	st := &state{
		roster:   roster,
		present:  roster,
		names:    names,
		opts:     readOptions(&opts),
		times:    g.times,
		locale:   game.MatchLocale(players, locales),
		seed:     g.seed(),
		profiles: make(map[string]profile),
		cast:     make(map[string]contestant),
		scores:   make(map[string]int),
		recasts:  make(map[string]int),
		phase:    phaseCasting,
	}
	st.tagOffers = offerTags(st.locale, st.rng(rngTags))
	st.advantages = seasonAdvantages(st.rng(rngAdvantages))
	for _, id := range roster {
		st.addScore(id, scoring.start, pb.ScoreReason_SCORE_REASON_START)
	}
	return st, enter(st), nil
}

// offerTags draws the casting details on offer, in the season's language.
func offerTags(locale string, r *rand.Rand) []string {
	idx := r.Perm(len(content.Tags))[:tagsOffered]
	out := make([]string, len(idx))
	for i, j := range idx {
		out[i] = content.Tags[j].in(locale)
	}
	return out
}

// Advance applies one event: a player's message, or a phase clock running out.
func (g *Game) Advance(current game.State, ev game.Event) (game.State, []game.Effect, error) {
	st, ok := current.(*state)
	if !ok {
		// The room only ever hands a game its own state; a mismatch is a bug.
		return current, nil, fmt.Errorf("encore: unexpected state type %T", current)
	}

	if ev.IsTimer() {
		if ev.Timer.Tag != st.tag() {
			// A clock from a phase already over. Leave the current one be.
			return st, []game.Effect{game.KeepTimer{}}, nil
		}
		next, effects := endPhase(st)
		return next, effects, nil
	}

	var msg pb.EncoreClientMessage
	if err := unmarshal.Unmarshal(ev.Data, &msg); err != nil {
		return st, nil, fmt.Errorf("encore: bad client message: %w", err)
	}

	switch body := msg.GetBody().(type) {
	case *pb.EncoreClientMessage_SetProfile:
		return advanceProfile(st, ev.PlayerID, body.SetProfile.GetTag(), body.SetProfile.GetLookId())
	case *pb.EncoreClientMessage_SubmitAnswer:
		return advanceAnswer(st, ev.PlayerID, body.SubmitAnswer.GetText(), body.SubmitAnswer.GetTargetId())
	case *pb.EncoreClientMessage_VoteAnswer:
		return advanceVote(st, ev.PlayerID, body.VoteAnswer.GetAnswerId())
	case *pb.EncoreClientMessage_UseAdvantage:
		return advanceUse(st, ev.PlayerID, body.UseAdvantage.GetTargetId())
	case *pb.EncoreClientMessage_VoteEliminate:
		return advanceElimVote(st, ev.PlayerID, body.VoteEliminate.GetPlayerId())
	case *pb.EncoreClientMessage_SubmitGoodbye:
		return advanceGoodbye(st, ev.PlayerID, body.SubmitGoodbye.GetText())
	case *pb.EncoreClientMessage_VoteFinale:
		return advanceFinaleVote(st, ev.PlayerID, body.VoteFinale.GetPlayerId())
	case *pb.EncoreClientMessage_SubmitSpeech:
		return advanceSpeech(st, ev.PlayerID, body.SubmitSpeech.GetText())
	case *pb.EncoreClientMessage_HostNewPrompt:
		return hostOnly(ev, st, advanceNewPrompt)
	case *pb.EncoreClientMessage_HostNext:
		return hostOnly(ev, st, advanceNext)
	case *pb.EncoreClientMessage_HostEnd:
		return hostOnly(ev, st, advanceEnd)
	case *pb.EncoreClientMessage_Finish:
		return hostOnly(ev, st, advanceFinish)
	default:
		return st, nil, fmt.Errorf("encore: unsupported message in phase %s", st.phase)
	}
}

// inPhase refuses an action from anyone not playing, or outside its phase.
// It is what makes "no votes after the vote has closed" true no matter what
// a client sends.
func inPhase(st *state, playerID string, want phase) error {
	if st.phase != want {
		return game.Reject(codeTooLate, "that is over (phase %s)", st.phase)
	}
	if !st.isPresent(playerID) {
		return game.Reject(codeNotPlaying, "%s is not playing this season", playerID)
	}
	return nil
}

// handedIn is the reply to anything a player hands in: what the server now
// holds for them, the progress everyone sees, and the clock.
func handedIn(next *state, playerID string, mine *pb.EncoreServerMessage) []game.Effect {
	return []game.Effect{
		game.Send{To: []string{playerID}, Msg: mine},
		game.Send{Msg: progress(next)},
		keepOrSettle(next),
	}
}

// advanceProfile takes a player's casting picks. They can change them until
// casting closes; the last one counts.
func advanceProfile(st *state, playerID, rawTag, lookID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseCasting); err != nil {
		return st, nil, err
	}
	tag := game.CleanText(rawTag)
	switch {
	case tag == "":
		return st, nil, game.Reject(codeTagEmpty, "the defining detail is empty")
	case utf8.RuneCountInString(tag) > maxTagLength:
		return st, nil, game.Reject(codeTagTooLong, "the defining detail is over %d characters", maxTagLength)
	}
	if _, ok := lookByID(lookID); !ok {
		return st, nil, game.Reject(codeNoSuchLook, "%q is not a look", lookID)
	}

	next := st.clone()
	p := profile{tag: tag, lookID: lookID}
	next.profiles[playerID] = p
	return next, handedIn(next, playerID, yourProfile(p)), nil
}

// advanceAnswer takes a player's challenge answer. They can change it until
// writing closes; the last one counts.
//
// In the accusation round it also takes who the answer accuses: someone else
// in this round who is still here. Any other round ignores a target, so a
// stray one from an old client does no harm.
func advanceAnswer(st *state, playerID, raw, target string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseWrite); err != nil {
		return st, nil, err
	}
	if !slices.Contains(st.players, playerID) {
		return st, nil, game.Reject(codeNotPlaying, "%s is not in this round", playerID)
	}
	text := game.CleanText(raw)
	switch {
	case text == "":
		return st, nil, game.Reject(codeAnswerEmpty, "the answer is empty")
	case utf8.RuneCountInString(text) > season[st.round].maxLength:
		return st, nil, game.Reject(codeAnswerTooLong, "the answer is over %d characters", season[st.round].maxLength)
	}
	if !st.accusation() {
		target = ""
	} else {
		switch {
		case target == "":
			return st, nil, game.Reject(codeTargetNeeded, "an accusation needs someone to accuse")
		case target == playerID || !slices.Contains(st.players, target) || !st.isPresent(target):
			return st, nil, game.Reject(codeBadTarget, "%s cannot accuse %q", playerID, target)
		}
	}

	next := st.clone()
	next.drafts[playerID] = text
	if target != "" {
		next.targets[playerID] = target
	}
	return next, handedIn(next, playerID, yourAnswer(text, target)), nil
}

// advanceFinaleVote takes one vote for who deserves to win: anyone still here
// but yourself. It cannot be changed.
func advanceFinaleVote(st *state, playerID, target string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseFinaleVote); err != nil {
		return st, nil, err
	}
	if _, done := st.finaleVotes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already voted", playerID)
	}
	if !st.isPresent(target) {
		return st, nil, game.Reject(codeNoSuchCandidate, "%q cannot be voted for", target)
	}
	if target == playerID {
		return st, nil, game.Reject(codeOwnVote, "%s voted for themselves", playerID)
	}

	next := st.clone()
	next.finaleVotes[playerID] = target
	return next, handedIn(next, playerID, yourFinaleVote(target)), nil
}

// advanceSpeech takes a winner's victory speech on the final screen, once.
// The final screen has no clock, so the speech is simply shown to everyone.
func advanceSpeech(st *state, playerID, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseFinal); err != nil {
		return st, nil, err
	}
	if !slices.Contains(winners(st.standings()), playerID) {
		return st, nil, game.Reject(codeNotWinner, "%s did not win", playerID)
	}
	if _, done := st.speeches[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already given their speech", playerID)
	}
	text := game.CleanText(raw)
	switch {
	case text == "":
		return st, nil, game.Reject(codeSpeechEmpty, "the speech is empty")
	case utf8.RuneCountInString(text) > maxSpeechLength:
		return st, nil, game.Reject(codeSpeechTooLong, "the speech is over %d characters", maxSpeechLength)
	}

	next := st.clone()
	if next.speeches == nil {
		// A map field starts as nil, and writing to a nil map panics. The
		// speeches map is only made here, when the first one arrives.
		next.speeches = make(map[string]string)
	}
	next.speeches[playerID] = text
	return next, []game.Effect{game.Send{Msg: victorySpeech(playerID, text)}}, nil
}

// advanceNewPrompt swaps the round's prompt for one it has not shown yet, and
// starts the round again from its intro. Answers already written were for the
// old prompt, so they are dropped.
func advanceNewPrompt(st *state) (game.State, []game.Effect, error) {
	if st.phase != phaseIntro && st.phase != phaseWrite {
		return st, nil, game.Reject(codeTooLate, "the prompt can only be swapped before the answers are in (phase %s)", st.phase)
	}
	next := st.clone()
	next.skips++
	if !next.drawPrompt() {
		return st, nil, game.Reject(codeNoMorePrompts, "every prompt for this round has been used")
	}
	next.drafts = make(map[string]string)
	next.targets = make(map[string]string)
	next.phase = phaseIntro
	return next, enter(next), nil
}

// advanceVote takes one vote for an answer: one with words in it, and never
// your own. The server checks authorship here, so the anonymous round stays
// fair even though nobody's phone knows who wrote what.
func advanceVote(st *state, playerID, answerID string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseVote); err != nil {
		return st, nil, err
	}
	if !slices.Contains(st.voters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s has nothing to vote for", playerID)
	}
	if _, done := st.votes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already voted", playerID)
	}
	i := slices.IndexFunc(st.answers, func(a answer) bool { return a.id == answerID })
	if i < 0 || st.answers[i].text == "" {
		return st, nil, game.Reject(codeNoSuchAnswer, "%q is not an answer you can vote for", answerID)
	}
	if st.answers[i].author == playerID {
		return st, nil, game.Reject(codeOwnAnswer, "%s voted for their own answer", playerID)
	}

	next := st.clone()
	next.votes[playerID] = answerID
	return next, handedIn(next, playerID, yourVote(answerID)), nil
}

// advanceUse aims the advantage a player holds. Once only.
func advanceUse(st *state, playerID, target string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseAdvantage); err != nil {
		return st, nil, err
	}
	used, holds := st.holders[playerID]
	if !holds {
		return st, nil, game.Reject(codeNoAdvantage, "%s holds no advantage", playerID)
	}
	if used != "" {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already used their advantage", playerID)
	}
	if !canTarget(st.advantage(), playerID, target, st.present) {
		return st, nil, game.Reject(codeBadTarget, "%s cannot use %s on %q", playerID, st.advantage(), target)
	}

	next := st.clone()
	next.holders[playerID] = target
	return next, handedIn(next, playerID, yourAdvantage(next, playerID)), nil
}

// advanceElimVote takes one secret vote to eliminate a contestant: one of
// the candidates, never yourself, and not at all if your vote was blocked.
// A vote for a protected contestant is taken and counts for nothing — the
// brief's rule, and it lets a player throw a vote away on purpose.
func advanceElimVote(st *state, playerID, target string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseElimVote); err != nil {
		return st, nil, err
	}
	if !slices.Contains(st.elimVoters, playerID) {
		return st, nil, game.Reject(codeCannotVote, "%s cannot vote this round", playerID)
	}
	if _, done := st.elimVotes[playerID]; done {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already voted", playerID)
	}
	if !slices.Contains(st.candidates, target) || !st.isPresent(target) {
		return st, nil, game.Reject(codeNoSuchCandidate, "%q cannot be voted for", target)
	}
	if target == playerID {
		return st, nil, game.Reject(codeOwnVote, "%s voted for themselves", playerID)
	}

	next := st.clone()
	next.elimVotes[playerID] = target
	return next, handedIn(next, playerID, yourElimVote(target)), nil
}

// advanceGoodbye takes the eliminated contestant's parting line. Once only.
func advanceGoodbye(st *state, playerID, raw string) (game.State, []game.Effect, error) {
	if err := inPhase(st, playerID, phaseGoodbye); err != nil {
		return st, nil, err
	}
	if playerID != st.eliminated {
		return st, nil, game.Reject(codeNotEliminated, "%s was not voted out", playerID)
	}
	if st.goodbyeSent {
		return st, nil, game.Reject(codeAlreadyDone, "%s has already said goodbye", playerID)
	}
	text := game.CleanText(raw)
	switch {
	case text == "":
		return st, nil, game.Reject(codeGoodbyeEmpty, "the goodbye is empty")
	case utf8.RuneCountInString(text) > maxGoodbyeLength:
		return st, nil, game.Reject(codeGoodbyeTooLong, "the goodbye is over %d characters", maxGoodbyeLength)
	}

	next := st.clone()
	next.goodbye = text
	next.goodbyeSent = true
	return next, handedIn(next, playerID, yourGoodbye(text)), nil
}

// hostOnly runs a host control, or refuses it for anyone else. The room says
// who the host is (game.Event.FromHost), and the host may be a main screen
// the game has no seat for.
func hostOnly(ev game.Event, st *state, do func(*state) (game.State, []game.Effect, error)) (game.State, []game.Effect, error) {
	if !ev.FromHost {
		return st, nil, game.Reject(codeNotHost, "%s is not the host", ev.PlayerID)
	}
	return do(st)
}

// advanceNext ends the current phase now, as if its clock had run out.
func advanceNext(st *state) (game.State, []game.Effect, error) {
	if st.phase == phaseFinal {
		return st, nil, game.Reject(codeMatchOver, "the season is over")
	}
	next, effects := endPhase(st)
	return next, effects, nil
}

// advanceEnd stops the season and shows the scores.
func advanceEnd(st *state) (game.State, []game.Effect, error) {
	if st.phase == phaseFinal {
		return st, nil, game.Reject(codeMatchOver, "the season is already over")
	}
	return endEarly(st)
}

// endEarly goes to the final scores before the season has run its course.
// Every point already given out stands; the round in progress is dropped.
func endEarly(st *state) (game.State, []game.Effect, error) {
	next := st.clone()
	next.endedEarly = true
	next.phase = phaseFinal
	return next, enter(next), nil
}

// advanceFinish closes the final screen and sends everyone to the lobby.
func advanceFinish(st *state) (game.State, []game.Effect, error) {
	if st.phase != phaseFinal {
		return st, nil, game.Reject(codeNotOver, "the season is still going")
	}
	return st, []game.Effect{game.EndGame{Reason: "finished"}}, nil
}
