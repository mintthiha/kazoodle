package friendprint

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run Friendprint inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does: it votes on
// the themes it was offered and fills its ballot from the roles and players
// it was told about.
//
// Nothing here sleeps. A Manager call returns only after the room goroutine
// has handled the command and called Send for every effect, so by the time
// GameAction returns, every message it caused is already in the inboxes
// below. The phase clocks are an hour long so no real timer fires mid-test;
// the host moves phases on with HostNext instead. The one test about real
// clocks waits on a channel, with a deadline.

// inbox is a Sender that keeps every Friendprint message it is sent. The room
// goroutine writes and the test goroutine reads, so a mutex guards the slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.FriendprintServerMessage
	// final, when set, is closed the first time a FinalResult arrives, so a
	// test can wait for the end of a match without polling. Set it before
	// the inbox is handed to the room, and never change it after.
	final chan struct{}
	once  sync.Once
}

func (b *inbox) Send(m *protocol.ServerMessage) {
	b.mu.Lock()
	defer b.mu.Unlock()
	// A resumed seat gets its whole game so far in one RoomJoined, and a real
	// client throws away what it had and rebuilds from that. So does this.
	if rj := m.GetRoomJoined(); rj != nil && rj.GetResumed() {
		b.msgs = nil
		for _, payload := range rj.GetGameEvents() {
			b.add(payload)
		}
		return
	}
	if ge := m.GetGameEvent(); ge != nil {
		b.add(ge.GetPayload())
	}
}

// add decodes one game event. The caller holds b.mu.
func (b *inbox) add(payload string) {
	var msg pb.FriendprintServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	b.msgs = append(b.msgs, &msg)
	if msg.GetFinalResult() != nil && b.final != nil {
		b.once.Do(func() { close(b.final) })
	}
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.FriendprintServerMessage) bool) *pb.FriendprintServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.msgs) - 1; i >= 0; i-- {
		if pick(b.msgs[i]) {
			return b.msgs[i]
		}
	}
	return nil
}

// newest is the last message received, whatever it is.
func (b *inbox) newest() *pb.FriendprintServerMessage {
	return b.latest(func(*pb.FriendprintServerMessage) bool { return true })
}

func mustLatest(t *testing.T, b *inbox, what string, pick func(*pb.FriendprintServerMessage) bool) *pb.FriendprintServerMessage {
	t.Helper()
	m := b.latest(pick)
	if m == nil {
		t.Fatalf("never got %s", what)
	}
	return m
}

// table is one room: a main screen and n phones.
type table struct {
	m      *room.Manager
	code   string
	screen room.JoinResult
	tv     *inbox
	phones []room.JoinResult
	boxes  []*inbox
}

func seat(t *testing.T, m *room.Manager, n int) *table {
	t.Helper()
	ctx := context.Background()
	tb := &table{m: m, tv: &inbox{final: make(chan struct{})}}
	var err error
	tb.screen, err = m.CreateScreen(ctx, "en", tb.tv)
	if err != nil {
		t.Fatalf("CreateScreen: %v", err)
	}
	tb.code = tb.screen.RoomCode
	for i := 0; i < n; i++ {
		box := &inbox{}
		res, err := m.Join(ctx, tb.code, fmt.Sprintf("P%d", i), "en", box)
		if err != nil {
			t.Fatalf("Join: %v", err)
		}
		tb.phones = append(tb.phones, res)
		tb.boxes = append(tb.boxes, box)
	}
	return tb
}

func (tb *table) send(t *testing.T, playerID string, msg *pb.FriendprintClientMessage) error {
	t.Helper()
	data, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return tb.m.GameAction(context.Background(), tb.code, playerID, "friendprint", data)
}

func (tb *table) next(t *testing.T) {
	t.Helper()
	if err := tb.send(t, tb.screen.Self.ID, nextMsg); err != nil {
		t.Fatalf("HostNext: %v", err)
	}
}

// everyone runs do for each phone at once, each from its own goroutine, the
// way real phones arrive. The room goroutine takes them one at a time.
func (tb *table) everyone(t *testing.T, do func(i int, id string) error) {
	t.Helper()
	// A WaitGroup counts goroutines still running: Add before starting one,
	// Done as it finishes, and Wait blocks until the count is back to zero.
	var wg sync.WaitGroup
	// Buffered to one slot per phone, so no goroutine blocks on its send
	// even though nothing reads until they have all finished.
	errs := make(chan error, len(tb.phones))
	for i, p := range tb.phones {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- do(i, p.Self.ID)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("refused: %v", err)
		}
	}
}

// allDoneOnTV checks the main screen's latest progress says everyone it
// waits on is done.
func (tb *table) allDoneOnTV(t *testing.T) {
	t.Helper()
	pg := mustLatest(t, tb.tv, "progress", func(m *pb.FriendprintServerMessage) bool { return m.GetProgress() != nil }).GetProgress()
	for _, row := range pg.GetPlayers() {
		if !row.GetDone() {
			t.Fatalf("%s is not done: %v", row.GetPlayerId(), pg)
		}
	}
}

// playRound plays one round from its theme vote to its leaderboard, every
// phone at once. Phone i's ballot gives role j to the player (i%split) seats
// after seat j, so split 1 is a unanimous round and split 2 ties every role
// at an even table. Tie-breaks are played out: the tied write a word and the
// voters vote for the first tied player who is not themselves. It returns
// how many points the round paid.
func (tb *table) playRound(t *testing.T, split int) int {
	t.Helper()
	tv := mustLatest(t, tb.tv, "a theme vote", func(m *pb.FriendprintServerMessage) bool { return m.GetThemeVotePhase() != nil }).GetThemeVotePhase()
	cast := tv.GetPlayerIds()
	tb.everyone(t, func(i int, id string) error {
		return tb.send(t, id, themeMsg(tv.GetThemes()[i%len(tv.GetThemes())].GetId()))
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → roles
	rp := mustLatest(t, tb.tv, "the roles", func(m *pb.FriendprintServerMessage) bool { return m.GetRolesPhase() != nil }).GetRolesPhase()
	if len(rp.GetRoles()) != len(cast) {
		t.Fatalf("%d roles for %d players", len(rp.GetRoles()), len(cast))
	}
	tb.next(t) // → assign

	tb.everyone(t, func(i int, id string) error {
		ballot := make(map[string]string)
		for j, r := range rp.GetRoles() {
			ballot[r.GetId()] = cast[(j+i%split)%len(cast)]
			// Saved after every pick, as a phone does.
			if err := tb.send(t, id, saveMsg(ballot)); err != nil {
				return err
			}
		}
		if err := tb.send(t, id, lockMsg); err != nil {
			return err
		}
		yb := mustLatest(t, tb.boxes[i], "its ballot", func(m *pb.FriendprintServerMessage) bool { return m.GetYourBallot() != nil }).GetYourBallot()
		if !yb.GetLocked() || len(yb.GetAssignments()) != len(cast) {
			return fmt.Errorf("phone %d's ballot came back as %v", i, yb)
		}
		return nil
	})
	tb.allDoneOnTV(t)
	// The screen was never sent anyone's ballot.
	if tb.tv.latest(func(m *pb.FriendprintServerMessage) bool { return m.GetYourBallot() != nil }) != nil {
		t.Fatal("the main screen was sent a ballot")
	}
	tb.next(t) // → the first reveal

	paid := 0
	for {
		switch body := tb.tv.newest().GetBody().(type) {
		case *pb.FriendprintServerMessage_RoleReveal:
			paid += len(body.RoleReveal.GetScorerIds()) * pointsPerMatch
			tb.next(t)

		case *pb.FriendprintServerMessage_Progress:
			// A tie-break just opened: the phase message is the one before
			// the progress. Which one says what to do.
			if dp := tb.tv.latest(func(m *pb.FriendprintServerMessage) bool {
				return m.GetDefencePhase() != nil || m.GetTieVotePhase() != nil
			}); dp.GetDefencePhase() != nil {
				for i, p := range tb.phones {
					for _, c := range dp.GetDefencePhase().GetCandidateIds() {
						if c == p.Self.ID {
							if err := tb.send(t, c, defenceMsg(fmt.Sprintf("word%d", i))); err != nil {
								t.Fatalf("defence: %v", err)
							}
						}
					}
				}
			} else {
				vote := dp.GetTieVotePhase()
				for _, voter := range vote.GetVoterIds() {
					for _, d := range vote.GetDefences() {
						if d.GetPlayerId() != voter {
							if d.GetWord() == "" {
								t.Fatalf("a defence went missing: %v", vote)
							}
							if err := tb.send(t, voter, tieVoteMsg(d.GetPlayerId())); err != nil {
								t.Fatalf("tie vote: %v", err)
							}
							break
						}
					}
				}
			}
			tb.allDoneOnTV(t)
			tb.next(t)

		case *pb.FriendprintServerMessage_TieResult:
			paid += len(body.TieResult.GetScorerIds())*pointsPerMatch + int(body.TieResult.GetBonus())
			tb.next(t)

		case *pb.FriendprintServerMessage_RoundRecap:
			if len(body.RoundRecap.GetResults()) != len(cast) {
				t.Fatalf("the recap has %d roles", len(body.RoundRecap.GetResults()))
			}
			for _, r := range body.RoundRecap.GetResults() {
				if r.GetWinnerId() == "" {
					t.Errorf("role %s went to nobody", r.GetRoleId())
				}
			}
			tb.next(t) // → standings
			return paid

		default:
			t.Fatalf("the reveal ran into %v", tb.tv.newest())
		}
	}
}

func slowManager(t *testing.T) *room.Manager {
	t.Helper()
	return newManager(t, timings{override: time.Hour, settle: time.Hour, grace: time.Hour})
}

func newManager(t *testing.T, times timings) *room.Manager {
	t.Helper()
	// Cancelling this context is what stops every room goroutine the
	// manager starts; t.Cleanup runs it when the test ends.
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	games := game.NewRegistry()
	games.Register("friendprint", &Game{seed: func() uint64 { return 7 }, times: times})
	return room.NewManager(ctx, games)
}

// TestWholeMatchesInRealRooms plays a default match at several table sizes,
// all side by side on one Manager: a unanimous round, then two where the
// table splits and every tie is fought out.
func TestWholeMatchesInRealRooms(t *testing.T) {
	m := slowManager(t)
	for _, size := range []int{3, 4, 6, 8, 12} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			if err := m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "friendprint", nil); err != nil {
				t.Fatalf("StartGame: %v", err)
			}
			tv := mustLatest(t, tb.tv, "the theme vote", func(m *pb.FriendprintServerMessage) bool { return m.GetThemeVotePhase() != nil }).GetThemeVotePhase()
			if len(tv.GetPlayerIds()) != size {
				t.Fatalf("%d players dealt in, want %d (the screen must not be one)", len(tv.GetPlayerIds()), size)
			}

			total := 0
			themes := map[string]bool{}
			for round := 1; round <= defaultRounds; round++ {
				split := 1
				if round > 1 {
					split = 2
				}
				paid := tb.playRound(t, split)
				// A unanimous round pays every player a point per role.
				if round == 1 && paid != size*size {
					t.Errorf("the unanimous round paid %d, want %d", paid, size*size)
				}
				total += paid
				theme := mustLatest(t, tb.tv, "the roles", func(m *pb.FriendprintServerMessage) bool { return m.GetRolesPhase() != nil }).GetRolesPhase().GetTheme().GetId()
				if themes[theme] {
					t.Errorf("round %d replayed theme %s", round, theme)
				}
				themes[theme] = true
				tb.next(t) // standings → next round, or the end
			}

			fr := mustLatest(t, tb.tv, "the final result", func(m *pb.FriendprintServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
			sum := 0
			for _, s := range fr.GetStandings() {
				sum += int(s.GetScore())
			}
			if sum != total || len(fr.GetStandings()) != size || len(fr.GetTitles()) != size || len(fr.GetWinnerIds()) == 0 {
				t.Errorf("final: scores add to %d (paid %d), %d standings, %d titles, winners %v",
					sum, total, len(fr.GetStandings()), len(fr.GetTitles()), fr.GetWinnerIds())
			}
			for i, box := range tb.boxes {
				got := mustLatest(t, box, "the final result", func(m *pb.FriendprintServerMessage) bool { return m.GetFinalResult() != nil })
				if got.GetFinalResult().GetWinnerIds()[0] != fr.GetWinnerIds()[0] {
					t.Errorf("phone %d shows another winner", i)
				}
			}
			if err := tb.send(t, tb.screen.Self.ID, finishMsg); err != nil {
				t.Fatalf("Finish: %v", err)
			}
		})
	}
}

func TestThirteenPlayersIsOneTooMany(t *testing.T) {
	tb := seat(t, slowManager(t), 13)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "friendprint", nil); err == nil {
		t.Fatal("a 13-player match started")
	}
}

// TestTheClocksAloneFinishAMatch starts a match nobody plays and lets real
// (very short) clocks run it: every theme is drawn, no ballot is filled in,
// every role goes to nobody, and the match still reaches its final screen.
// Nothing may wait on a player forever.
func TestTheClocksAloneFinishAMatch(t *testing.T) {
	ms := time.Millisecond
	tb := seat(t, newManager(t, timings{override: ms, settle: ms}), 3)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "friendprint", nil); err != nil {
		t.Fatal(err)
	}
	// select waits on whichever channel is ready first: the match ending,
	// or the deadline. No sleeping and no polling.
	select {
	case <-tb.tv.final:
	case <-time.After(10 * time.Second):
		t.Fatal("the match never finished on its clocks")
	}
	fr := mustLatest(t, tb.tv, "the final result", func(m *pb.FriendprintServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
	if fr.GetEndedEarly() || len(fr.GetWinnerIds()) != 0 {
		t.Errorf("an unplayed match: %v", fr)
	}
	for _, title := range fr.GetTitles() {
		if !title.GetFallback() {
			t.Errorf("an unplayed match gave out a real title: %v", title)
		}
	}
}

// TestAPhoneThatDropsKeepsItsSavedBallot drops a phone halfway through its
// ballot, brings it back on a new connection, and checks it is handed what it
// had saved and can carry on from there. This is the brief's "preserve their
// last saved choices and let them reconnect".
func TestAPhoneThatDropsKeepsItsSavedBallot(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, slowManager(t), 3)
	if err := tb.m.StartGame(ctx, tb.code, tb.screen.Self.ID, "friendprint", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → roles
	tb.next(t) // → assign
	rp := mustLatest(t, tb.tv, "the roles", func(m *pb.FriendprintServerMessage) bool { return m.GetRolesPhase() != nil }).GetRolesPhase()
	roles := rp.GetRoles()
	ids := []string{tb.phones[0].Self.ID, tb.phones[1].Self.ID, tb.phones[2].Self.ID}

	phone := tb.phones[0]
	half := map[string]string{roles[0].GetId(): ids[1]}
	if err := tb.send(t, phone.Self.ID, saveMsg(half)); err != nil {
		t.Fatal(err)
	}
	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}

	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	mustLatest(t, back, "the roles", func(m *pb.FriendprintServerMessage) bool { return m.GetRolesPhase() != nil })
	yb := mustLatest(t, back, "its ballot", func(m *pb.FriendprintServerMessage) bool { return m.GetYourBallot() != nil }).GetYourBallot()
	if yb.GetLocked() || yb.GetAssignments()[roles[0].GetId()] != ids[1] {
		t.Errorf("the replay says %v", yb)
	}

	// It finishes the ballot from where it left off, and locks it.
	full := map[string]string{roles[0].GetId(): ids[1], roles[1].GetId(): ids[2], roles[2].GetId(): ids[0]}
	if err := tb.send(t, phone.Self.ID, saveMsg(full)); err != nil {
		t.Fatal(err)
	}
	if err := tb.send(t, phone.Self.ID, lockMsg); err != nil {
		t.Fatal(err)
	}
	// A lock resent — a phone retrying after the drop — is refused.
	if err := tb.send(t, phone.Self.ID, lockMsg); err == nil {
		t.Error("a ballot was locked twice")
	}
}

// TestTheHostLeavingHandsTheControlsOn plays without a main screen: the phone
// that created the room hosts, leaves mid-round, and the next phone can then
// move the match on.
func TestTheHostLeavingHandsTheControlsOn(t *testing.T) {
	ctx := context.Background()
	m := slowManager(t)
	boxes := []*inbox{{}, {}, {}, {}}
	hostRes, err := m.Create(ctx, "Host", "en", boxes[0])
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{hostRes.Self.ID}
	for i := 1; i < len(boxes); i++ {
		res, err := m.Join(ctx, hostRes.RoomCode, fmt.Sprintf("P%d", i), "en", boxes[i])
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, res.Self.ID)
	}
	send := func(id string, msg *pb.FriendprintClientMessage) error {
		data, _ := protojson.Marshal(msg) // a fixed, valid message: cannot fail
		return m.GameAction(ctx, hostRes.RoomCode, id, "friendprint", data)
	}
	if err := m.StartGame(ctx, hostRes.RoomCode, ids[0], "friendprint", nil); err != nil {
		t.Fatal(err)
	}
	if err := send(ids[1], nextMsg); err == nil {
		t.Fatal("a player who is not the host moved the match on")
	}
	if err := m.Leave(ctx, hostRes.RoomCode, ids[0], room.LeaveExplicit); err != nil {
		t.Fatal(err)
	}
	if err := send(ids[1], nextMsg); err != nil {
		t.Fatalf("the new host's Next: %v", err)
	}
	rp := mustLatest(t, boxes[1], "the roles", func(m *pb.FriendprintServerMessage) bool { return m.GetRolesPhase() != nil }).GetRolesPhase()
	// The round was dealt to four before the host left, and keeps its shape.
	if len(rp.GetRoles()) != 4 {
		t.Errorf("%d roles after the host left mid-round, want 4", len(rp.GetRoles()))
	}
}
