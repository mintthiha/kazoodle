package room

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/protocol"
)

// ─── Commands ────────────────────────────────────────────────────────────────
//
// A command is a request handed to a room's goroutine. Every state change a
// room makes starts as a command received on its cmds channel; there is no
// other way in. Because only the run goroutine ever handles them, the room's
// fields need no locking.

type command interface{ isCommand() }

type joinCmd struct {
	player Player
	sender Sender
	token  string // the secret that will reclaim this seat
	// reply is buffered (capacity 1) so the run goroutine can always hand back
	// the result without blocking, even if the caller has since stopped
	// waiting (its context was cancelled).
	reply chan joinReply
}

type joinReply struct {
	self    Player
	roster  []Player
	hostID  string
	offline []string
}

type leaveCmd struct {
	playerID string
	reason   LeaveReason
	// ack is closed by the run goroutine once the leave is fully applied: the
	// member is gone and, if it was the last one, the room has been removed
	// from the Manager. Callers wait on it so that state they check right after
	// Leave returns (a room count, say) is already up to date.
	ack chan struct{}
}

type echoCmd struct {
	playerID string
	text     string
	ack      chan struct{}
}

// startGameCmd and gameActionCmd carry a buffered reply channel: nil means the
// action succeeded, a non-nil error is reported back to the acting client.
type startGameCmd struct {
	playerID string
	gameID   string
	options  []byte
	reply    chan error
}

type gameActionCmd struct {
	playerID string
	gameID   string
	data     []byte
	reply    chan error
}

// setGameOptionsCmd is host-only, like startGameCmd, and carries the same
// kind of payload (a game's proto3-JSON start-options). Unlike startGameCmd
// it never touches gm/gameState — the room only relays it to every member as
// a GameOptionsChanged broadcast so the lobby can show the host's pending
// choice.
type setGameOptionsCmd struct {
	playerID string
	gameID   string
	options  []byte
	reply    chan error
}

// timerCmd is an expired game.Timer coming back in. It is the one command not
// sent by a player: the clock's goroutine sends it so that the expiry is
// handled by the room goroutine like everything else, in line behind any
// player action already waiting.
//
// gen says which arming this is. A timer that fired just as the room moved on
// has already queued this command and cannot be recalled, so run compares gen
// against the room's current one and drops a stale expiry. There is no reply
// channel: nothing is waiting for the answer.
type timerCmd struct {
	gen uint64
	tag string
}

// kickCmd is the host removing another member. reply is buffered for the same
// reason joinCmd's is.
type kickCmd struct {
	hostID   string
	targetID string
	reply    chan error
}

func (joinCmd) isCommand()           {}
func (kickCmd) isCommand()           {}
func (leaveCmd) isCommand()          {}
func (echoCmd) isCommand()           {}
func (startGameCmd) isCommand()      {}
func (gameActionCmd) isCommand()     {}
func (setGameOptionsCmd) isCommand() {}
func (timerCmd) isCommand()          {}

// ─── Room ────────────────────────────────────────────────────────────────────

// Room is a single game room. Exactly one goroutine — the one running run —
// ever reads or writes the fields below the line, so they need no
// synchronization. Everything else interacts with a Room by sending a command.
type Room struct {
	code  string
	games *game.Registry // shared, read-only lookup table

	// cmds is unbuffered: a caller hands a command straight to run, or blocks
	// until run is ready (or the room is gone). With no queue, no command can
	// be left sitting unprocessed after the room shuts down.
	cmds chan command

	// closed is closed exactly once, by run, just before it returns. Callers
	// select on it to notice a room that has torn down, instead of blocking on
	// cmds forever.
	closed chan struct{}

	// onEmpty is called by run (still on the room goroutine) once the last
	// member leaves, so the Manager can drop this room from its map. It must
	// not send anything back into this room.
	onEmpty func(code string)

	// cancel stops run's context. run calls it on the way out to release the
	// context it derived from the Manager's.
	cancel context.CancelFunc

	// clock is how timers are scheduled. Nil means the real one; tests
	// substitute a fake they can fire by hand.
	clock clock

	// ─── below: touched only by run ───
	members map[string]*member
	order   []string // player IDs in join order, for a stable roster
	hostID  string   // the player who may start games; "" only before anyone joins

	// ownerScreen is the main screen that created this room, or "". The room is
	// that screen's show, so it gets the host role back whenever it reconnects:
	// a TV that reloads would otherwise hand the room to a phone for good.
	ownerScreen string

	// The running game, or nil. gameState is opaque; only gm interprets it.
	gm        game.Game
	gameID    string
	gameState game.State

	// The outstanding game timer, if the running game asked for one. timer is
	// the handle to cancel it with; timerGen identifies the current arming so
	// that an expiry already in flight can be told apart from a live one.
	// Both are only ever touched by run.
	timer    stopper
	timerGen uint64
}

// clockOf returns the room's clock, defaulting to the real one. Rooms built
// by a Manager get whatever clock that Manager was given, which is how tests
// drive time without sleeping.
func (r *Room) clockOf() clock {
	if r.clock == nil {
		return realClock{}
	}
	return r.clock
}

// member is one seat in the room. Everything on it belongs to the room goroutine.
type member struct {
	player Player

	// sender is nil while the player is disconnected and their seat is held. Go
	// through send or online rather than calling it directly.
	sender Sender

	// token is the secret that reclaims this seat from a new connection.
	token string

	// seated is true when this player was dealt into the running game. events is
	// every game event they have been sent in it, so they can be replayed to a
	// new connection. Both are reset when a game starts and when it ends.
	seated bool
	events []string

	// grace is the clock on a held seat, and graceGen identifies its current
	// arming, the same way timerGen does for the game timer.
	grace    stopper
	graceGen uint64
}

// newRoom creates a room and starts its goroutine. parent is the Manager's
// context; cancelling it (server shutdown) ends the room.
func newRoom(parent context.Context, code string, games *game.Registry, onEmpty func(string)) *Room {
	ctx, cancel := context.WithCancel(parent)
	r := &Room{
		code:    code,
		games:   games,
		cmds:    make(chan command),
		closed:  make(chan struct{}),
		onEmpty: onEmpty,
		cancel:  cancel,
		members: make(map[string]*member),
	}
	go r.run(ctx)
	return r
}

// run is the room's single owning goroutine. It handles one command at a time
// until either the room empties out or its context is cancelled, then cleans up
// and returns. Those are the only two ways a room ends.
func (r *Room) run(ctx context.Context) {
	// Ordering matters: close(closed) must be the very last thing, so that a
	// caller woken by it sees every earlier cleanup (onEmpty in particular)
	// already done.
	defer close(r.closed)
	defer r.cancel()
	// Stop any outstanding game timer as the room goes away. Its goroutine
	// would exit on its own anyway — it selects on r.closed — but leaving a
	// clock running for a room that no longer exists is how phantom players
	// happen.
	defer r.cancelTimer()
	defer r.cancelAllGrace()

	for {
		select {
		case <-ctx.Done():
			// Server shutdown. Drop the room; connections notice their own
			// sockets closing separately.
			return

		case c := <-r.cmds:
			switch cmd := c.(type) {
			case joinCmd:
				r.applyJoin(cmd)

			case kickCmd:
				err := r.applyKick(cmd)
				cmd.reply <- err
				if len(r.members) == 0 {
					r.onEmpty(r.code)
					return
				}

			case echoCmd:
				r.applyEcho(cmd)
				close(cmd.ack)

			case startGameCmd:
				cmd.reply <- r.applyStartGame(cmd)

			case gameActionCmd:
				cmd.reply <- r.applyGameAction(cmd)

			case setGameOptionsCmd:
				cmd.reply <- r.applySetGameOptions(cmd)

			case timerCmd:
				r.applyTimer(cmd)

			case disconnectCmd:
				r.applyDisconnect(cmd)
				close(cmd.ack)

			case resumeCmd:
				cmd.reply <- r.applyResume(cmd)

			case graceCmd:
				r.applyGrace(cmd)
				// A held seat running out can be the room's last member leaving.
				// No caller is waiting here, unlike the leaveCmd case below.
				if len(r.members) == 0 {
					r.onEmpty(r.code)
					return
				}

			case leaveCmd:
				r.applyLeave(cmd)
				if len(r.members) == 0 {
					// Last player gone. Unregister from the Manager before we
					// ack, so a caller checking room state the instant Leave
					// returns sees this room already gone.
					r.onEmpty(r.code)
					close(cmd.ack)
					return
				}
				close(cmd.ack)
			}
		}
	}
}

func (r *Room) applyJoin(cmd joinCmd) {
	// Naming happens here, not in the Manager, because the roster is the only
	// place that knows which names are already taken — and because this
	// goroutine is the only one reading it, two players joining at the same
	// moment cannot both be told a name is free.
	// A screen keeps its blank name: it is shown as "Main screen" in each
	// reader's own language, and it never appears on a ballot.
	if taken := r.displayNames(); cmd.player.Screen {
		cmd.player.DisplayName = ""
	} else if cmd.player.DisplayName == "" {
		cmd.player.DisplayName = guestName(cmd.player.Locale, taken)
	} else {
		cmd.player.DisplayName = uniqueName(cmd.player.DisplayName, taken)
	}
	r.members[cmd.player.ID] = &member{player: cmd.player, sender: cmd.sender, token: cmd.token}
	r.order = append(r.order, cmd.player.ID)
	if r.hostID == "" {
		r.hostID = cmd.player.ID
		if cmd.player.Screen {
			r.ownerScreen = cmd.player.ID
		}
	}

	// The newcomer learns the whole roster (themselves included) and the host
	// from the reply; everyone already here is told about the newcomer.
	cmd.reply <- joinReply{self: cmd.player, roster: r.roster(), hostID: r.hostID, offline: r.offlineIDs()}
	r.broadcastExcept(cmd.player.ID, msgPlayerJoined(cmd.player))
}

func (r *Room) applyLeave(cmd leaveCmd) {
	m, ok := r.members[cmd.playerID]
	if !ok {
		// Already gone — e.g. an explicit leave followed by the socket closing.
		// Nothing to do and nothing to broadcast.
		return
	}
	r.cancelGrace(m)
	delete(r.members, cmd.playerID)
	r.order = removeString(r.order, cmd.playerID)
	r.broadcast(msgPlayerLeft(cmd.playerID))

	// A game in progress now has one fewer player. Games that implement
	// game.Leaver decide for themselves what that means; the rest can't
	// survive their player set changing under them, so they're ended.
	if r.gm != nil {
		r.applyGameLeave(cmd.playerID)
	}

	// If the host left and anyone remains, the longest-present player takes over,
	// preferring one who is actually connected.
	if cmd.playerID == r.hostID && len(r.order) > 0 {
		r.hostID = r.firstOnline()
		if r.hostID == "" {
			r.hostID = r.order[0]
		}
		r.broadcast(msgHostChanged(r.hostID))
	}
}

// applyGameLeave tells the running game that a player left, if it's a game
// that wants to know, and ends it otherwise. The departing member is already
// out of r.members by the time this runs, so any effect addressed to them is
// dropped by applyEffects.
//
// A Leave that errors is a bug in the game, not something a player did, and
// there is no client to report it to â the one who caused it has left. So it
// is logged and the round ended, the same treatment a game that can't handle
// departures at all gets.
func (r *Room) applyGameLeave(playerID string) {
	lv, ok := r.gm.(game.Leaver)
	if !ok {
		r.broadcast(msgGameEnded(r.gameID, "player_left"))
		r.clearGame()
		return
	}

	next, effects, err := lv.Leave(r.gameState, playerID)
	if err != nil {
		log.Printf("room %s: game %q Leave(%s): %v", r.code, r.gameID, playerID, err)
		r.broadcast(msgGameEnded(r.gameID, "player_left"))
		r.clearGame()
		return
	}
	r.gameState = next
	r.applyEffects(effects)
}

func (r *Room) applyEcho(cmd echoCmd) {
	if _, ok := r.members[cmd.playerID]; !ok {
		return
	}
	r.broadcast(msgEchoResult(cmd.text, cmd.playerID))
}

// applyStartGame handles a host's StartGame. It returns an error to report back
// to that client; nil means the game is now running.
func (r *Room) applyStartGame(cmd startGameCmd) error {
	if cmd.playerID != r.hostID {
		return ErrNotHost
	}
	if r.gm != nil {
		return ErrGameInProgress
	}
	g, ok := r.games.Lookup(cmd.gameID)
	if !ok {
		return ErrUnknownGame
	}

	// Nobody is dealt in while their connection is down: the round would sit
	// waiting for a player who may well have closed the tab. If they come back
	// they wait in the lobby for the next game, and the lobby's own grace clock
	// is still running if they do not.
	players := make([]game.Player, 0, len(r.order))
	for _, id := range r.order {
		// A main screen is in the room to show the game, not to play it.
		if m := r.members[id]; m.online() && !m.player.Screen {
			players = append(players, game.Player{ID: id, Locale: m.player.Locale, Name: m.player.DisplayName})
		}
	}

	state, effects, err := g.Init(players, cmd.options)
	if err != nil {
		return fmt.Errorf("start %q: %w", cmd.gameID, err)
	}

	for _, id := range r.order {
		m := r.members[id]
		m.seated, m.events = m.online(), nil
	}
	r.gm, r.gameID, r.gameState = g, cmd.gameID, state
	r.broadcast(msgGameStarted(cmd.gameID))
	r.applyEffects(effects)
	return nil
}

// applySetGameOptions handles a host's SetGameOptions. Unlike applyStartGame
// it does not look the game up or touch game state — it only checks who's
// allowed to send it, then relays the options to the whole room (host
// included) so every screen shows the same pending choice.
func (r *Room) applySetGameOptions(cmd setGameOptionsCmd) error {
	if cmd.playerID != r.hostID {
		return ErrNotHost
	}
	if r.gm != nil {
		return ErrGameInProgress
	}
	if _, ok := r.games.Lookup(cmd.gameID); !ok {
		return ErrUnknownGame
	}
	r.broadcast(msgGameOptionsChanged(cmd.gameID, cmd.options))
	return nil
}

// applyGameAction feeds one player event into the running game and applies
// whatever the game asks for in return.
func (r *Room) applyGameAction(cmd gameActionCmd) error {
	if r.gm == nil {
		return ErrNoActiveGame
	}
	if cmd.gameID != r.gameID {
		return ErrWrongGame
	}
	if _, ok := r.members[cmd.playerID]; !ok {
		return ErrNoActiveGame // not in the room; nothing to act on
	}

	next, effects, err := r.gm.Advance(r.gameState, game.Event{
		PlayerID: cmd.playerID,
		Data:     cmd.data,
		FromHost: cmd.playerID == r.hostID,
		Now:      r.clockOf().Now(),
	})
	if err != nil {
		return err
	}
	r.gameState = next
	r.applyEffects(effects)
	return nil
}

// applyEffects carries out what a game returned from Init or Advance.
//
// It also enforces a game timer's lifetime: reaching here means the game
// accepted an event, so whatever clock was running for the previous one is
// now void. A game that still wants a clock returns a game.Timer among these
// effects and gets a fresh one. Nothing has to remember to cancel, and a clue
// timer cannot fire into the voting phase.
//
// Note what is NOT here: a refused action returns an error, applyEffects is
// never reached, and the clock keeps running — so submitting clues the rules
// reject does not buy a player more time.
func (r *Room) applyEffects(effects []game.Effect) {
	if !keepsTimer(effects) {
		r.cancelTimer()
	}

	for _, e := range effects {
		switch ef := e.(type) {
		case game.Send:
			msg := r.wrapGameEvent(ef.Msg)
			if msg == nil {
				continue
			}
			to := ef.To
			if len(to) == 0 {
				to = r.order
			}
			payload := msg.GetGameEvent().GetPayload()
			for _, id := range to {
				if m, ok := r.members[id]; ok {
					m.logEvent(payload)
					m.send(msg)
				}
			}

		case game.EndGame:
			r.broadcast(msgGameEnded(r.gameID, ef.Reason))
			r.clearGame()

		case game.Timer:
			r.armTimer(ef)

		case game.KeepTimer:
			// Already acted on, above: its only effect is that the clock was
			// not cancelled on the way in.

		default:
			// The effect set is closed, so this means a new effect type was
			// added and this switch was not. Silently dropping it would look
			// like the game misbehaving.
			log.Printf("room %s: game %q returned an unhandled effect %T", r.code, r.gameID, e)
		}
	}
}

// keepsTimer reports whether these effects ask for the running clock to be
// left alone. Checked before anything is applied, because cancelling and then
// discovering the game wanted the clock kept is not recoverable — the timer
// is already gone.
func keepsTimer(effects []game.Effect) bool {
	for _, e := range effects {
		if _, ok := e.(game.KeepTimer); ok {
			return true
		}
	}
	return false
}

// wrapGameEvent JSON-encodes a game message and puts it in a ServerMessage.
// Returns nil (and logs) if the message somehow won't marshal — that's a bug in
// the game, not something a player did, so it must not crash the room.
func (r *Room) wrapGameEvent(m proto.Message) *protocol.ServerMessage {
	raw, err := protojson.Marshal(m)
	if err != nil {
		log.Printf("room %s: marshalling %q game event: %v", r.code, r.gameID, err)
		return nil
	}
	return &protocol.ServerMessage{
		Payload: &protocol.ServerMessage_GameEvent{
			GameEvent: &protocol.GameEvent{GameId: r.gameID, Payload: string(raw)},
		},
	}
}

func (r *Room) clearGame() {
	r.gm, r.gameID, r.gameState = nil, "", nil
	for _, m := range r.members {
		m.seated, m.events = false, nil
	}
	// Belt and braces: applyEffects already cancelled on the way in, but a
	// game can also be cleared from paths that never produced effects at all
	// (a Leave that errored, a game with no Leaver).
	r.cancelTimer()
}

// displayNames is every name currently in use in the room, in no particular
// order. Used to keep a guest name from colliding with anything.
func (r *Room) displayNames() []string {
	out := make([]string, 0, len(r.members))
	for _, m := range r.members {
		out = append(out, m.player.DisplayName)
	}
	return out
}

// roster returns the members in join order as a fresh slice. Player is an
// all-value type, so the copy is safe to hand to another goroutine.
func (r *Room) roster() []Player {
	out := make([]Player, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.members[id].player)
	}
	return out
}

// broadcast sends m to every connected member, in join order.
func (r *Room) broadcast(m *protocol.ServerMessage) {
	for _, id := range r.order {
		r.members[id].send(m)
	}
}

// broadcastExcept sends m to every connected member except exceptID.
func (r *Room) broadcastExcept(exceptID string, m *protocol.ServerMessage) {
	for _, id := range r.order {
		if id == exceptID {
			continue
		}
		r.members[id].send(m)
	}
}

// ─── Entry points used by Manager ───────────────────────────────────────────
//
// These just move a command onto cmds and wait for the outcome. Each select
// guards against the room having shut down (closed) and against the caller's
// context being cancelled, so none of them can block forever.

func (r *Room) join(ctx context.Context, p Player, token string, s Sender) (joinReply, error) {
	cmd := joinCmd{player: p, sender: s, token: token, reply: make(chan joinReply, 1)}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return joinReply{}, ErrRoomNotFound
	case <-ctx.Done():
		return joinReply{}, ctx.Err()
	}
	select {
	case rep := <-cmd.reply:
		return rep, nil
	case <-r.closed:
		return joinReply{}, ErrRoomNotFound
	case <-ctx.Done():
		return joinReply{}, ctx.Err()
	}
}

func (r *Room) leave(ctx context.Context, playerID string, reason LeaveReason) error {
	cmd := leaveCmd{playerID: playerID, reason: reason, ack: make(chan struct{})}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return nil // room already gone: the player is, by definition, not in it
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-cmd.ack:
		return nil
	case <-r.closed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) echo(ctx context.Context, playerID, text string) error {
	cmd := echoCmd{playerID: playerID, text: text, ack: make(chan struct{})}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-cmd.ack:
		return nil
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) startGame(ctx context.Context, playerID, gameID string, options []byte) error {
	cmd := startGameCmd{playerID: playerID, gameID: gameID, options: options, reply: make(chan error, 1)}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-cmd.reply:
		return err
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) setGameOptions(ctx context.Context, playerID, gameID string, options []byte) error {
	cmd := setGameOptionsCmd{playerID: playerID, gameID: gameID, options: options, reply: make(chan error, 1)}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-cmd.reply:
		return err
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) gameAction(ctx context.Context, playerID, gameID string, data []byte) error {
	cmd := gameActionCmd{playerID: playerID, gameID: gameID, data: data, reply: make(chan error, 1)}
	select {
	case r.cmds <- cmd:
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-cmd.reply:
		return err
	case <-r.closed:
		return ErrRoomNotFound
	case <-ctx.Done():
		return ctx.Err()
	}
}

func removeString(s []string, v string) []string {
	for i, x := range s {
		if x == v {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}
