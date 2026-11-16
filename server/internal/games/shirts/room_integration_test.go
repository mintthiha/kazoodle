package shirts

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run Shirt Showdown inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does: it draws,
// writes, designs from the hand it was dealt, and votes on the battle it was
// shown.
//
// Nothing here waits or sleeps. A Manager call returns only after the room
// goroutine has handled the command and called Send for every effect, so by
// the time GameAction returns, every message it caused is already in the
// inboxes below. The phase clocks are an hour long so no real timer can fire
// mid-test; the screen, as host, moves phases on with HostNext instead.

// inbox is a Sender that keeps every Shirt Showdown message it is sent. The
// room goroutine writes and the test goroutine reads, so a mutex guards the
// slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.ShirtsServerMessage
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
	var msg pb.ShirtsServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err == nil {
		b.msgs = append(b.msgs, &msg)
	}
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.ShirtsServerMessage) bool) *pb.ShirtsServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.msgs) - 1; i >= 0; i-- {
		if pick(b.msgs[i]) {
			return b.msgs[i]
		}
	}
	return nil
}

func mustLatest(t *testing.T, b *inbox, what string, pick func(*pb.ShirtsServerMessage) bool) *pb.ShirtsServerMessage {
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
	tb := &table{m: m, tv: &inbox{}}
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

func (tb *table) send(t *testing.T, playerID string, msg *pb.ShirtsClientMessage) error {
	t.Helper()
	data, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return tb.m.GameAction(context.Background(), tb.code, playerID, "shirts", data)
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

// allDoneOnTV checks the main screen's latest progress says every player is
// done.
func (tb *table) allDoneOnTV(t *testing.T) {
	t.Helper()
	pp := mustLatest(t, tb.tv, "progress", func(m *pb.ShirtsServerMessage) bool { return m.GetPhaseProgress() != nil }).GetPhaseProgress()
	for _, row := range pp.GetPlayers() {
		if !row.GetDone() {
			t.Fatalf("%s is not done: %v", row.GetPlayerId(), pp)
		}
	}
}

// createRound plays a creation round's draw, slogan and design phases from
// the intro, every phone doing everything asked of it.
func (tb *table) createRound(t *testing.T) {
	t.Helper()
	tb.next(t) // intro → draw
	dp := mustLatest(t, tb.tv, "the draw phase", func(m *pb.ShirtsServerMessage) bool { return m.GetDrawPhase() != nil }).GetDrawPhase()
	tb.everyone(t, func(i int, id string) error {
		for k := 0; k < int(dp.GetCount()); k++ {
			if err := tb.send(t, id, drawMsg(k, scribble(i*10+k))); err != nil {
				return err
			}
		}
		return nil
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → slogans

	sp := mustLatest(t, tb.tv, "the slogan phase", func(m *pb.ShirtsServerMessage) bool { return m.GetSloganPhase() != nil }).GetSloganPhase()
	tb.everyone(t, func(i int, id string) error {
		for k := 0; k < int(sp.GetMin()); k++ {
			if err := tb.send(t, id, sloganMsg(k, fmt.Sprintf("slogan %d by %d", k, i))); err != nil {
				return err
			}
		}
		return tb.send(t, id, finishSlogansMsg)
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → design: the deal

	tb.everyone(t, func(i int, id string) error {
		hand := mustLatest(t, tb.boxes[i], "a hand", func(m *pb.ShirtsServerMessage) bool { return m.GetYourHand() != nil }).GetYourHand()
		if len(hand.GetDrawings()) == 0 || len(hand.GetSlogans()) == 0 {
			return fmt.Errorf("player %d was dealt %v", i, hand)
		}
		last := len(hand.GetSlogans()) - 1
		return tb.send(t, id, shirtMsg(hand.GetDrawings()[0].GetId(), hand.GetSlogans()[last].GetId(),
			&pb.Layout{ShirtColor: shirtColors[i%len(shirtColors)], Text: pb.TextPlacement_TEXT_PLACEMENT_TOP}))
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → gallery
}

// showdown plays a gauntlet from its gallery: every phone votes for the
// shirt with the lower id, a stand-in for taste. It returns the round winner.
func (tb *table) showdown(t *testing.T) *pb.RoundWinner {
	t.Helper()
	gal := mustLatest(t, tb.tv, "the gallery", func(m *pb.ShirtsServerMessage) bool { return m.GetGallery() != nil }).GetGallery()
	tb.next(t) // gallery → battle 1
	for range 100 {
		latest := mustLatest(t, tb.tv, "a battle or the winner", func(m *pb.ShirtsServerMessage) bool {
			return m.GetBattlePhase() != nil || m.GetRoundWinner() != nil
		})
		if rw := latest.GetRoundWinner(); rw != nil {
			if int(rw.GetWins()) > len(gal.GetShirts())-1 {
				t.Errorf("winner won %d of %d battles", rw.GetWins(), len(gal.GetShirts())-1)
			}
			return rw
		}
		bp := latest.GetBattlePhase()
		pick := bp.GetChampionId()
		if compareIDs(bp.GetChallengerId(), pick) < 0 {
			pick = bp.GetChallengerId()
		}
		tb.everyone(t, func(_ int, id string) error { return tb.send(t, id, voteMsg(pick)) })
		vp := mustLatest(t, tb.tv, "vote progress", func(m *pb.ShirtsServerMessage) bool { return m.GetVoteProgress() != nil }).GetVoteProgress()
		if vp.GetVoted() != vp.GetTotal() || int(vp.GetTotal()) != len(tb.phones) {
			t.Fatalf("%d of %d voted", vp.GetVoted(), vp.GetTotal())
		}
		tb.next(t) // close the vote
		br := mustLatest(t, tb.tv, "a result", func(m *pb.ShirtsServerMessage) bool { return m.GetBattleResult() != nil }).GetBattleResult()
		if br.GetWinnerId() != pick || br.GetLoser().GetDesignerId() == "" {
			t.Fatalf("everyone voted %s, result %v", pick, br)
		}
		tb.next(t) // the result → the next battle, or the winner
	}
	t.Fatal("the showdown never ended")
	return nil
}

func newManager(t *testing.T) *room.Manager {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	slow := timings{}
	for _, d := range []*time.Duration{&slow.intro, &slow.perDrawing, &slow.slogans, &slow.design, &slow.gallery,
		&slow.battle, &slow.rematch, &slow.result, &slow.roundWinner, &slow.grace, &slow.settle} {
		*d = time.Hour
	}
	games := game.NewRegistry()
	games.Register("shirts", &Game{seed: func() uint64 { return 7 }, times: slow})
	return room.NewManager(ctx, games)
}

// TestWholeMatchInRealRooms plays a full two-round match with its final at
// each table size the spec asks for, all three tables side by side on one
// Manager. Each table is its own parallel subtest.
func TestWholeMatchInRealRooms(t *testing.T) {
	m := newManager(t)
	for _, size := range []int{3, 8, 12} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			if err := m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "shirts", nil); err != nil {
				t.Fatalf("StartGame: %v", err)
			}
			intro := mustLatest(t, tb.tv, "the intro", func(m *pb.ShirtsServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
			if len(intro.GetPlayerIds()) != size {
				t.Fatalf("%d players dealt in, want %d (the screen must not be one)", len(intro.GetPlayerIds()), size)
			}

			var winners []string
			for round := 1; round <= 2; round++ {
				tb.createRound(t)
				gal := mustLatest(t, tb.tv, "the gallery", func(m *pb.ShirtsServerMessage) bool { return m.GetGallery() != nil }).GetGallery()
				if len(gal.GetShirts()) != size {
					t.Fatalf("round %d: %d shirts, want %d", round, len(gal.GetShirts()), size)
				}
				rw := tb.showdown(t)
				winners = append(winners, rw.GetShirtId())
				tb.next(t) // round winner → the next intro
			}

			final := mustLatest(t, tb.tv, "the final", func(m *pb.ShirtsServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
			if !final.GetFinal() {
				t.Fatalf("expected the final, got %v", final)
			}
			tb.next(t) // intro → gallery
			champ := tb.showdown(t)
			if !champ.GetFinal() {
				t.Errorf("final winner not marked final: %v", champ)
			}
			tb.next(t) // → the final screen

			fr := mustLatest(t, tb.tv, "the final result", func(m *pb.ShirtsServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
			if fr.GetChampionId() != champ.GetShirtId() || fr.GetEndedEarly() {
				t.Errorf("champion %q, final winner %q", fr.GetChampionId(), champ.GetShirtId())
			}
			if len(fr.GetShirts()) != 2*size || len(fr.GetRounds()) != 3 {
				t.Errorf("%d shirts, %d rounds", len(fr.GetShirts()), len(fr.GetRounds()))
			}
			// Every phone sees the same final screen.
			for i, box := range tb.boxes {
				got := mustLatest(t, box, "the final result", func(m *pb.ShirtsServerMessage) bool { return m.GetFinalResult() != nil })
				if got.GetFinalResult().GetChampionId() != fr.GetChampionId() {
					t.Errorf("phone %d shows champion %q", i, got.GetFinalResult().GetChampionId())
				}
			}

			if err := tb.send(t, tb.screen.Self.ID, finishMsg); err != nil {
				t.Fatalf("Finish: %v", err)
			}
		})
	}
}

func TestThirteenPlayersIsOneTooMany(t *testing.T) {
	tb := seat(t, newManager(t), 13)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "shirts", nil); err == nil {
		t.Fatal("a 13-player match started")
	}
}

// TestAPhoneThatDropsPicksUpWhereItLeftOff drops a phone halfway through
// drawing, brings it back on a new connection, and checks it is told how far
// it had got and can carry on from there.
func TestAPhoneThatDropsPicksUpWhereItLeftOff(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, newManager(t), 3)
	if err := tb.m.StartGame(ctx, tb.code, tb.screen.Self.ID, "shirts", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → draw
	phone := tb.phones[0]
	if err := tb.send(t, phone.Self.ID, drawMsg(0, scribble(1))); err != nil {
		t.Fatal(err)
	}

	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	// Drawing goes on without it: another phone hands one in meanwhile.
	if err := tb.send(t, tb.phones[1].Self.ID, drawMsg(0, scribble(2))); err != nil {
		t.Fatal(err)
	}

	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	yd := mustLatest(t, back, "its drawing count", func(m *pb.ShirtsServerMessage) bool { return m.GetYourDrawing() != nil }).GetYourDrawing()
	if yd.GetDone() != 1 {
		t.Fatalf("the replay says %d drawings done, want 1", yd.GetDone())
	}
	pp := mustLatest(t, back, "progress", func(m *pb.ShirtsServerMessage) bool { return m.GetPhaseProgress() != nil }).GetPhaseProgress()
	if pp.GetPlayers()[1].GetCount() != 1 {
		t.Errorf("the replay missed what happened while it was away: %v", pp)
	}

	// Resending the drawing it already handed in is refused; the next one
	// is taken.
	if err := tb.send(t, phone.Self.ID, drawMsg(0, scribble(1))); err == nil {
		t.Error("a resent drawing was taken twice")
	}
	if err := tb.send(t, phone.Self.ID, drawMsg(1, scribble(3))); err != nil {
		t.Errorf("the next drawing was refused: %v", err)
	}
}
