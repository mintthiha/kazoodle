package lastcall

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run Last Call inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does.
//
// Nothing here sleeps. A Manager call returns only after the room goroutine
// has handled the command and called Send for every effect, so by the time
// GameAction returns, every message it caused is already in the inboxes below.
// The phase clocks are an hour long so no real timer fires mid-test; the host
// moves phases on with HostNext instead. The one test about real clocks waits
// on a channel, with a deadline.

// inbox is a Sender that keeps every Last Call message it is sent. The room
// goroutine writes and the test goroutine reads, so a mutex guards the slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.LastcallServerMessage
	// over, when set, is closed the first time a GameOver arrives, so a test
	// can wait for the end of a match without polling. Set it before the
	// inbox is handed to the room, and never change it after.
	over chan struct{}
	once sync.Once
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
	var msg pb.LastcallServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	b.msgs = append(b.msgs, &msg)
	if msg.GetGameOver() != nil && b.over != nil {
		b.once.Do(func() { close(b.over) })
	}
}

// phase is the newest message that began a phase, or nil.
func (b *inbox) phase() *pb.LastcallServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, m := range slices.Backward(b.msgs) {
		switch m.GetBody().(type) {
		case *pb.LastcallServerMessage_Progress, *pb.LastcallServerMessage_YourPick, *pb.LastcallServerMessage_YourMove,
			*pb.LastcallServerMessage_YourSum, *pb.LastcallServerMessage_YourEntry, *pb.LastcallServerMessage_YourSelection,
			*pb.LastcallServerMessage_Paused, *pb.LastcallServerMessage_Resumed:
		default:
			return m
		}
	}
	return nil
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.LastcallServerMessage) bool) *pb.LastcallServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, m := range slices.Backward(b.msgs) {
		if pick(m) {
			return m
		}
	}
	return nil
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
	tb := &table{m: m, tv: &inbox{over: make(chan struct{})}}
	var err error
	tb.screen, err = m.CreateScreen(ctx, "en", tb.tv)
	if err != nil {
		t.Fatalf("CreateScreen: %v", err)
	}
	tb.code = tb.screen.RoomCode
	for i := range n {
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

func (tb *table) start(t *testing.T, options string) {
	t.Helper()
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "lastcall", []byte(options)); err != nil {
		t.Fatalf("StartGame: %v", err)
	}
}

func (tb *table) send(id string, msg *pb.LastcallClientMessage) error {
	data, err := protojson.Marshal(msg)
	if err != nil {
		return err
	}
	return tb.m.GameAction(context.Background(), tb.code, id, "lastcall", data)
}

func (tb *table) next(t *testing.T) {
	t.Helper()
	if err := tb.send(tb.screen.Self.ID, nextMsg); err != nil {
		t.Fatalf("HostNext: %v", err)
	}
}

// everyone runs do for each phone at once, each from its own goroutine, the
// way real phones arrive. The room goroutine takes them one at a time.
func (tb *table) everyone(t *testing.T, do func(i int, id string) error) {
	t.Helper()
	var wg sync.WaitGroup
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

// play has every phone do whatever the phase asks of it, knowing only what it
// was sent, then moves the match on.
func (tb *table) play(t *testing.T) {
	t.Helper()
	switch m := tb.tv.phase(); {
	case m.GetQuestionPhase() != nil:
		tb.everyone(t, func(i int, id string) error { return tb.send(id, pickMsg(i%4)) })
	case m.GetFloorStep() != nil:
		st := m.GetFloorStep()
		tb.everyone(t, func(i int, id string) error { return tb.playStep(st, i, id) })
	case m.GetEscapeQuestion() != nil:
		runners := m.GetEscapeQuestion().GetRunners()
		tb.everyone(t, func(i int, id string) error {
			k := slices.IndexFunc(runners, func(r *pb.Runner) bool { return r.GetPlayerId() == id })
			if runners[k].GetCaught() {
				return nil
			}
			return tb.send(id, selectMsg(int32(i%2)))
		})
	}
	tb.next(t)
}

// playStep is one phone's part in one step of a challenge.
func (tb *table) playStep(st *pb.FloorStep, i int, id string) error {
	risk := slices.Contains(st.GetAtRiskIds(), id)
	switch st.GetStep() {
	case pb.Step_STEP_WATCH:
		return nil
	case pb.Step_STEP_POISON:
		if risk {
			return nil
		}
		return tb.send(id, moveMsg(poisonMove(int32(i)%st.GetGlasses())))
	case pb.Step_STEP_VOTE:
		own := ""
		if m := tb.boxes[i].latest(func(m *pb.LastcallServerMessage) bool { return m.GetYourEntry() != nil }); m != nil && risk {
			own = m.GetYourEntry().GetEntryId()
		}
		for _, e := range st.GetEntries() {
			if e.GetId() != own {
				return tb.send(id, moveMsg(voteMove(e.GetId())))
			}
		}
		return fmt.Errorf("phone %d had nothing to vote for", i)
	}
	if !risk {
		if st.GetBets() {
			return tb.send(id, moveMsg(betMove(st.GetAtRiskIds()[0])))
		}
		return nil
	}
	switch st.GetChallenge() {
	case pb.Challenge_CHALLENGE_POISON:
		return tb.send(id, moveMsg(drinkMove(int32(i)%st.GetGlasses())))
	case pb.Challenge_CHALLENGE_MEMORY:
		return tb.send(id, moveMsg(tilesMove(int32(i))))
	case pb.Challenge_CHALLENGE_SCRAMBLE:
		return tb.send(id, moveMsg(wordMove(st.GetLetters()[0]+st.GetLetters()[1])))
	case pb.Challenge_CHALLENGE_SUMS:
		// Each phone does one sum fewer than the one before it, reading each
		// sum off its own last message.
		for range len(tb.phones) - i {
			s := tb.boxes[i].latest(func(m *pb.LastcallServerMessage) bool { return m.GetYourSum() != nil }).GetYourSum()
			var a, b, c int
			ans := 0
			if n, _ := fmt.Sscanf(s.GetText(), "%d × %d + %d", &a, &b, &c); n >= 2 {
				ans = a*b + c
			} else if n, _ := fmt.Sscanf(s.GetText(), "%d + %d", &a, &b); n == 2 {
				ans = a + b
			} else if n, _ := fmt.Sscanf(s.GetText(), "%d − %d", &a, &b); n == 2 {
				ans = a - b
			}
			if err := tb.send(id, moveMsg(sumMove(int(s.GetIndex()), ans))); err != nil {
				return err
			}
		}
		return nil
	case pb.Challenge_CHALLENGE_SKETCH:
		return tb.send(id, moveMsg(drawMove(10, 10, 900, int32(i))))
	case pb.Challenge_CHALLENGE_GREED:
		return tb.send(id, moveMsg(takeMove(int32(100*(i+1)))))
	case pb.Challenge_CHALLENGE_BETRAY:
		return tb.send(id, moveMsg(betrayMove(i%2 == 0)))
	default:
		return tb.send(id, moveMsg(textMove(fmt.Sprintf("answer %d", i))))
	}
}

func newManager(t *testing.T, times timings) *room.Manager {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	games := game.NewRegistry()
	games.Register("lastcall", &Game{seed: func() uint64 { return 7 }, times: times})
	return room.NewManager(ctx, games)
}

func slowManager(t *testing.T) *room.Manager {
	t.Helper()
	return newManager(t, timings{override: time.Hour, settle: time.Hour, grace: time.Hour})
}

// TestWholeMatchesInRealRooms plays a default match at several table sizes,
// side by side on one Manager.
func TestWholeMatchesInRealRooms(t *testing.T) {
	m := slowManager(t)
	for _, size := range []int{3, 4, 7, 12} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			tb.start(t, "")
			if got := len(tb.tv.phase().GetMatchIntro().GetPlayerIds()); got != size {
				t.Fatalf("%d players dealt in, want %d (the screen must not be one)", got, size)
			}
			for range 300 {
				if tb.tv.phase().GetGameOver() != nil {
					break
				}
				tb.play(t)
			}
			over := tb.tv.phase().GetGameOver()
			if over == nil {
				t.Fatalf("no end in sight: %v", tb.tv.phase())
			}
			if over.GetWinnerId() == "" || len(over.GetStandings()) != size {
				t.Errorf("game over %v", over)
			}
			for i, box := range tb.boxes {
				if box.phase().GetGameOver().GetWinnerId() != over.GetWinnerId() {
					t.Errorf("phone %d shows another winner", i)
				}
			}
			if err := tb.send(tb.screen.Self.ID, finishMsg); err != nil {
				t.Fatalf("Finish: %v", err)
			}
		})
	}
}

// TestTheClocksAloneFinishAMatch starts a match nobody plays and lets real
// (very short) clocks run it. Nothing may wait on a player forever.
func TestTheClocksAloneFinishAMatch(t *testing.T) {
	ms := time.Millisecond
	tb := seat(t, newManager(t, timings{override: ms, settle: ms}), 3)
	tb.start(t, "")
	select {
	case <-tb.tv.over:
	case <-time.After(20 * time.Second):
		t.Fatal("the match never finished on its clocks")
	}
	if over := tb.tv.phase().GetGameOver(); over.GetWinnerId() == "" {
		t.Errorf("an unplayed match still has a furthest runner: %v", over)
	}
}

// TestAPhoneThatDropsKeepsItsAnswer drops a phone after it answered, brings it
// back on a new connection, and checks the replay still knows.
func TestAPhoneThatDropsKeepsItsAnswer(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, slowManager(t), 3)
	tb.start(t, "")
	tb.next(t) // → question
	phone := tb.phones[0]
	if err := tb.send(phone.Self.ID, pickMsg(2)); err != nil {
		t.Fatal(err)
	}
	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatal(err)
	}
	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatal(err)
	}
	if back.phase().GetQuestionPhase() == nil {
		t.Fatalf("came back to %v", back.phase())
	}
	pick := back.latest(func(m *pb.LastcallServerMessage) bool { return m.GetYourPick() != nil })
	if pick.GetYourPick().GetAnswer() != 2 {
		t.Errorf("the replay's answer is %v", pick)
	}
	if err := tb.send(phone.Self.ID, pickMsg(1)); err == nil {
		t.Error("it could answer again")
	}
}
