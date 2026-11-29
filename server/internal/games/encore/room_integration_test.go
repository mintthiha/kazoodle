package encore

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run Encore House inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does.
//
// Nothing here sleeps. A Manager call returns only after the room goroutine
// has handled the command and called Send for every effect, so by the time
// GameAction returns, every message it caused is already in the inboxes
// below. Phase clocks are an hour long so no real timer fires mid-test; the
// host moves phases on with HostNext. The one test about real clocks waits
// on a channel, with a deadline.

// inbox is a Sender that keeps every Encore message it is sent. The room
// goroutine writes and the test goroutine reads, so a mutex guards the
// slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.EncoreServerMessage
	// final, when set, is closed the first time a FinalResult arrives, so a
	// test can wait for the season to end without polling. Set it before the
	// inbox is handed to the room, and never change it after.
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
	var msg pb.EncoreServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	b.msgs = append(b.msgs, &msg)
	if msg.GetFinalResult() != nil && b.final != nil {
		b.once.Do(func() { close(b.final) })
	}
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.EncoreServerMessage) bool) *pb.EncoreServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.msgs) - 1; i >= 0; i-- {
		if pick(b.msgs[i]) {
			return b.msgs[i]
		}
	}
	return nil
}

// all is a copy of every message received, oldest first.
func (b *inbox) all() []*pb.EncoreServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*pb.EncoreServerMessage(nil), b.msgs...)
}

// isPhase picks the broadcasts that open a phase: not progress, and not any
// player's private message.
func isPhase(m *pb.EncoreServerMessage) bool {
	switch m.GetBody().(type) {
	case *pb.EncoreServerMessage_CastingPhase, *pb.EncoreServerMessage_CastReveal, *pb.EncoreServerMessage_RoundIntro,
		*pb.EncoreServerMessage_WritePhase, *pb.EncoreServerMessage_AnswersPhase, *pb.EncoreServerMessage_VotePhase,
		*pb.EncoreServerMessage_ChallengeResult, *pb.EncoreServerMessage_AdvantagePhase,
		*pb.EncoreServerMessage_EliminationVotePhase, *pb.EncoreServerMessage_EliminationResult,
		*pb.EncoreServerMessage_GoodbyePhase, *pb.EncoreServerMessage_Reentry, *pb.EncoreServerMessage_FinaleVotePhase,
		*pb.EncoreServerMessage_FinalResult:
		return true
	}
	return false
}

func mustLatest(t *testing.T, b *inbox, what string, pick func(*pb.EncoreServerMessage) bool) *pb.EncoreServerMessage {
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

func (tb *table) send(t *testing.T, playerID string, msg *pb.EncoreClientMessage) error {
	t.Helper()
	data, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return tb.m.GameAction(context.Background(), tb.code, playerID, "encore", data)
}

func (tb *table) next(t *testing.T) {
	t.Helper()
	if err := tb.send(t, tb.screen.Self.ID, nextMsg); err != nil {
		t.Fatalf("HostNext: %v", err)
	}
}

// everyone runs do for each phone at once, each from its own goroutine, the
// way real phones arrive. The room goroutine takes them one at a time.
func (tb *table) everyone(t *testing.T, do func(i int, id string, box *inbox) error) {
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
			errs <- do(i, p.Self.ID, tb.boxes[i])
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
	pg := mustLatest(t, tb.tv, "progress", func(m *pb.EncoreServerMessage) bool { return m.GetProgress() != nil }).GetProgress()
	for _, row := range pg.GetPlayers() {
		if !row.GetDone() {
			t.Fatalf("%s is not done: %v", row.GetPlayerId(), pg)
		}
	}
}

// playSeason plays a whole season from casting to the final result, every
// phone acting only on what it was sent, and the host pressing Next once
// each phase is done.
func (tb *table) playSeason(t *testing.T) *pb.FinalResult {
	t.Helper()
	for range 500 {
		current := mustLatest(t, tb.tv, "a phase", isPhase)
		switch body := current.GetBody().(type) {
		case *pb.EncoreServerMessage_CastingPhase:
			cp := body.CastingPhase
			tb.everyone(t, func(i int, id string, _ *inbox) error {
				return tb.send(t, id, profileMsg(cp.GetTags()[i%len(cp.GetTags())], cp.GetLooks()[i%len(cp.GetLooks())].GetId()))
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_WritePhase:
			ri := mustLatest(t, tb.tv, "the round", func(m *pb.EncoreServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
			tb.everyone(t, func(i int, id string, _ *inbox) error {
				text := fmt.Sprintf("answer from phone %d", i)
				if ri.GetKind() == pb.RoundKind_ROUND_KIND_ACCUSATION {
					// Accuse the next phone round the table.
					return tb.send(t, id, accuseMsg(text, tb.phones[(i+1)%len(tb.phones)].Self.ID))
				}
				return tb.send(t, id, answerMsg(text))
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_VotePhase:
			tb.everyone(t, func(_ int, id string, box *inbox) error {
				ap := box.latest(func(m *pb.EncoreServerMessage) bool { return m.GetAnswersPhase() != nil }).GetAnswersPhase()
				mine := box.latest(func(m *pb.EncoreServerMessage) bool { return m.GetYourEntry() != nil }).GetYourEntry().GetAnswerId()
				for _, a := range ap.GetAnswers() {
					if a.GetText() != "" && a.GetId() != mine {
						return tb.send(t, id, voteMsg(a.GetId()))
					}
				}
				return fmt.Errorf("%s had nothing to vote for", id)
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_AdvantagePhase:
			tb.everyone(t, func(i int, id string, _ *inbox) error {
				for _, h := range body.AdvantagePhase.GetHolderIds() {
					if h == id {
						// Someone else: valid for every aimed advantage.
						other := tb.phones[(i+1)%len(tb.phones)].Self.ID
						return tb.send(t, id, useMsg(other))
					}
				}
				return nil
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_EliminationVotePhase:
			ev := body.EliminationVotePhase
			tb.everyone(t, func(_ int, id string, _ *inbox) error {
				for _, b := range ev.GetBlockedIds() {
					if b == id {
						return nil
					}
				}
				for _, c := range ev.GetCandidateIds() {
					if c != id {
						return tb.send(t, id, elimMsg(c))
					}
				}
				return nil
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_GoodbyePhase:
			if err := tb.send(t, body.GoodbyePhase.GetPlayerId(), goodbyeMsg("See you in five minutes")); err != nil {
				t.Fatalf("goodbye: %v", err)
			}

		case *pb.EncoreServerMessage_FinaleVotePhase:
			// Everyone votes for the next phone round the table.
			tb.everyone(t, func(i int, id string, _ *inbox) error {
				return tb.send(t, id, finaleMsg(tb.phones[(i+1)%len(tb.phones)].Self.ID))
			})
			tb.allDoneOnTV(t)

		case *pb.EncoreServerMessage_FinalResult:
			return body.FinalResult
		}
		tb.next(t)
	}
	t.Fatal("the season never ended")
	return nil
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
	games.Register("encore", &Game{seed: func() uint64 { return 7 }, times: times})
	return room.NewManager(ctx, games)
}

// TestWholeSeasonsInRealRooms plays a whole season at several table sizes,
// side by side on one Manager.
func TestWholeSeasonsInRealRooms(t *testing.T) {
	m := slowManager(t)
	for _, size := range []int{4, 6, 9} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			if err := m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "encore", nil); err != nil {
				t.Fatalf("StartGame: %v", err)
			}
			cp := mustLatest(t, tb.tv, "casting", func(m *pb.EncoreServerMessage) bool { return m.GetCastingPhase() != nil }).GetCastingPhase()
			if len(cp.GetPlayerIds()) != size {
				t.Fatalf("%d players cast, want %d (the screen must not be one)", len(cp.GetPlayerIds()), size)
			}

			fr := tb.playSeason(t)
			if len(fr.GetStandings()) != size || len(fr.GetWinnerIds()) == 0 || fr.GetEndedEarly() || len(fr.GetFinaleVotes()) == 0 {
				t.Fatalf("final %v", fr)
			}
			recasts := 0
			for _, s := range fr.GetStandings() {
				recasts += int(s.GetRecasts())
			}
			if recasts != len(season) {
				t.Errorf("%d recasts in a season of %d rounds", recasts, len(season))
			}

			// The main screen never saw a score, or anyone's private message,
			// before the final result.
			for _, msg := range tb.tv.all() {
				if !isPhase(msg) && msg.GetProgress() == nil {
					t.Fatalf("the main screen was sent %v", msg)
				}
			}
			// Each phone was last told exactly its final score.
			for i, box := range tb.boxes {
				ys := mustLatest(t, box, "a score", func(m *pb.EncoreServerMessage) bool { return m.GetYourScore() != nil }).GetYourScore()
				for _, s := range fr.GetStandings() {
					if s.GetPlayerId() == tb.phones[i].Self.ID && s.GetScore() != ys.GetScore() {
						t.Errorf("phone %d was last told %d, final says %d", i, ys.GetScore(), s.GetScore())
					}
				}
			}
			if err := tb.send(t, tb.screen.Self.ID, finishMsg); err != nil {
				t.Fatalf("Finish: %v", err)
			}
		})
	}
}

func TestTheTableIsFourToNine(t *testing.T) {
	for _, n := range []int{3, 10} {
		tb := seat(t, slowManager(t), n)
		if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "encore", nil); err == nil {
			t.Errorf("a %d-player season started", n)
		}
	}
}

// TestNamesComeFromTheRoom: the cast goes by the names the phones joined
// with, which only the room knew until the season started.
func TestNamesComeFromTheRoom(t *testing.T) {
	tb := seat(t, slowManager(t), 4)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "encore", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → cast
	cr := mustLatest(t, tb.tv, "the cast", func(m *pb.EncoreServerMessage) bool { return m.GetCastReveal() != nil }).GetCastReveal()
	for i, c := range cr.GetContestants() {
		if want := fmt.Sprintf("P%d", i); c.GetName() != want {
			t.Errorf("contestant %d is %q, want %q", i, c.GetName(), want)
		}
	}
}

// TestTheClocksAloneFinishASeason starts a season nobody plays and lets real
// (very short) clocks run it: everyone cast by default, no answers, every
// elimination drawn. Nothing may wait on a player forever.
func TestTheClocksAloneFinishASeason(t *testing.T) {
	ms := time.Millisecond
	tb := seat(t, newManager(t, timings{override: ms, settle: ms}), 4)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "encore", nil); err != nil {
		t.Fatal(err)
	}
	// select waits on whichever channel is ready first: the season ending,
	// or the deadline. No sleeping and no polling.
	select {
	case <-tb.tv.final:
	case <-time.After(10 * time.Second):
		t.Fatal("the season never finished on its clocks")
	}
	fr := mustLatest(t, tb.tv, "the final result", func(m *pb.EncoreServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
	if fr.GetEndedEarly() || len(fr.GetStandings()) != 4 {
		t.Errorf("an unplayed season: %v", fr)
	}
}

// TestAPhoneThatDropsKeepsItsScoreAndAnswer drops a phone after it has
// answered, brings it back on a new connection, and checks the replay hands
// it its private score and its answer, and that it can carry on.
func TestAPhoneThatDropsKeepsItsScoreAndAnswer(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, slowManager(t), 4)
	if err := tb.m.StartGame(ctx, tb.code, tb.screen.Self.ID, "encore", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → cast
	tb.next(t) // → intro
	tb.next(t) // → write
	phone := tb.phones[0]
	if err := tb.send(t, phone.Self.ID, answerMsg("written before the drop")); err != nil {
		t.Fatal(err)
	}
	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}

	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	ys := mustLatest(t, back, "its score", func(m *pb.EncoreServerMessage) bool { return m.GetYourScore() != nil }).GetYourScore()
	ya := mustLatest(t, back, "its answer", func(m *pb.EncoreServerMessage) bool { return m.GetYourAnswer() != nil }).GetYourAnswer()
	if ys.GetScore() != int32(scoring.start) || ya.GetText() != "written before the drop" {
		t.Errorf("the replay says %v and %v", ys, ya)
	}
	mustLatest(t, back, "the write phase", func(m *pb.EncoreServerMessage) bool { return m.GetWritePhase() != nil })

	// It edits the answer from where it left off.
	if err := tb.send(t, phone.Self.ID, answerMsg("edited after coming back")); err != nil {
		t.Fatal(err)
	}
	if got := back.latest(func(m *pb.EncoreServerMessage) bool { return m.GetYourAnswer() != nil }).GetYourAnswer().GetText(); !strings.HasPrefix(got, "edited") {
		t.Errorf("answer now %q", got)
	}
}
