package wordworks

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run WordWorks inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does: it answers
// the icebreakers it was asked, builds answers from the tiles it was dealt,
// and votes on the answers it was shown.
//
// Nothing here sleeps. A Manager call returns only after the room goroutine
// has handled the command and called Send for every effect, so by the time
// GameAction returns, every message it caused is already in the inboxes
// below. The phase clocks are an hour long so no real timer fires mid-test;
// the host moves phases on with HostNext instead. The one test about real
// clocks waits on a channel, with a deadline.

// inbox is a Sender that keeps every WordWorks message it is sent. The room
// goroutine writes and the test goroutine reads, so a mutex guards the slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.WordworksServerMessage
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
	var msg pb.WordworksServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	b.msgs = append(b.msgs, &msg)
	if msg.GetFinalResult() != nil && b.final != nil {
		b.once.Do(func() { close(b.final) })
	}
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.WordworksServerMessage) bool) *pb.WordworksServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.msgs) - 1; i >= 0; i-- {
		if pick(b.msgs[i]) {
			return b.msgs[i]
		}
	}
	return nil
}

func mustLatest(t *testing.T, b *inbox, what string, pick func(*pb.WordworksServerMessage) bool) *pb.WordworksServerMessage {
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

func (tb *table) send(t *testing.T, playerID string, msg *pb.WordworksClientMessage) error {
	t.Helper()
	data, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return tb.m.GameAction(context.Background(), tb.code, playerID, "wordworks", data)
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
	pp := mustLatest(t, tb.tv, "progress", func(m *pb.WordworksServerMessage) bool { return m.GetPhaseProgress() != nil }).GetPhaseProgress()
	for _, row := range pp.GetPlayers() {
		if !row.GetDone() {
			t.Fatalf("%s is not done: %v", row.GetPlayerId(), pp)
		}
	}
}

// warmUp has every phone answer both its icebreakers, each in words that say
// whose they are.
func (tb *table) warmUp(t *testing.T, round int32) {
	t.Helper()
	tb.everyone(t, func(i int, id string) error {
		yw := mustLatest(t, tb.boxes[i], "icebreakers", func(m *pb.WordworksServerMessage) bool { return m.GetYourWarmup() != nil }).GetYourWarmup()
		for k := range yw.GetPrompts() {
			text := fmt.Sprintf("player%d says round%d thing%d plus extra words", i, round, k)
			if err := tb.send(t, id, warmupMsg(k, text)); err != nil {
				return err
			}
		}
		return nil
	})
	tb.allDoneOnTV(t)
}

// playPrompt plays one prompt from its answer phase to its results: every
// phone saves a draft, then submits its first three tiles plus a helper, and
// votes for the first answer on its ballot that is not its own.
func (tb *table) playPrompt(t *testing.T) *pb.PromptResults {
	t.Helper()
	tb.everyone(t, func(i int, id string) error {
		yp := mustLatest(t, tb.boxes[i], "a pool", func(m *pb.WordworksServerMessage) bool { return m.GetYourPool() != nil }).GetYourPool()
		mine := fmt.Sprintf("player%d", i)
		var ids []string
		for _, tl := range yp.GetTiles() {
			if tl.GetText() == mine {
				return fmt.Errorf("player %d was dealt their own name while others' words were left", i)
			}
			if len(ids) < 3 && !slices.Contains(yp.GetSpentIds(), tl.GetId()) {
				ids = append(ids, tl.GetId())
			}
		}
		ids = append(ids, yp.GetHelpers()[0].GetId())
		if err := tb.send(t, id, draftMsg(ids[:1]...)); err != nil {
			return err
		}
		return tb.send(t, id, answerMsg(ids...))
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → vote

	vp := mustLatest(t, tb.tv, "the vote", func(m *pb.WordworksServerMessage) bool { return m.GetVotePhase() != nil }).GetVotePhase()
	if len(vp.GetAnswers()) != len(tb.phones) {
		t.Fatalf("%d answers for %d players", len(vp.GetAnswers()), len(tb.phones))
	}
	tb.everyone(t, func(i int, id string) error {
		own := mustLatest(t, tb.boxes[i], "a ballot", func(m *pb.WordworksServerMessage) bool { return m.GetYourBallot() != nil }).GetYourBallot().GetOwnAnswerId()
		// Voting for your own answer is refused, and costs nothing.
		if err := tb.send(t, id, voteMsg(own)); err == nil {
			return fmt.Errorf("player %d voted for their own answer", i)
		}
		for _, a := range vp.GetAnswers() {
			if a.GetId() != own {
				return tb.send(t, id, voteMsg(a.GetId()))
			}
		}
		return fmt.Errorf("player %d had nothing to vote for", i)
	})
	prog := mustLatest(t, tb.tv, "vote progress", func(m *pb.WordworksServerMessage) bool { return m.GetVoteProgress() != nil }).GetVoteProgress()
	if prog.GetVoted() != prog.GetTotal() || int(prog.GetTotal()) != len(tb.phones) {
		t.Fatalf("%d of %d voted", prog.GetVoted(), prog.GetTotal())
	}
	tb.next(t) // → results
	return mustLatest(t, tb.tv, "results", func(m *pb.WordworksServerMessage) bool { return m.GetPromptResults() != nil }).GetPromptResults()
}

func slowManager(t *testing.T) *room.Manager {
	t.Helper()
	return newManager(t, timings{override: time.Hour, settle: time.Hour, grace: time.Hour})
}

func newManager(t *testing.T, times timings) *room.Manager {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	games := game.NewRegistry()
	games.Register("wordworks", &Game{seed: func() uint64 { return 7 }, times: times})
	return room.NewManager(ctx, games)
}

// TestWholeMatchesInRealRooms plays a default match at each table size the
// spec asks to test, all four tables side by side on one Manager.
func TestWholeMatchesInRealRooms(t *testing.T) {
	m := slowManager(t)
	for _, size := range []int{3, 4, 6, 10} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			if err := m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "wordworks", nil); err != nil {
				t.Fatalf("StartGame: %v", err)
			}
			intro := mustLatest(t, tb.tv, "the intro", func(m *pb.WordworksServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
			if len(intro.GetPlayerIds()) != size {
				t.Fatalf("%d players dealt in, want %d (the screen must not be one)", len(intro.GetPlayerIds()), size)
			}

			paid := 0
			for round := int32(1); round <= rounds; round++ {
				tb.next(t) // intro → warm-up
				tb.warmUp(t, round)
				tb.next(t) // → pool
				pool := mustLatest(t, tb.tv, "the pool", func(m *pb.WordworksServerMessage) bool { return m.GetPoolPhase() != nil }).GetPoolPhase()
				if len(pool.GetWords()) == 0 {
					t.Fatal("the pool beat shows no words")
				}
				tb.next(t) // → the first prompt
				for k := range defaultPrompts {
					pr := tb.playPrompt(t)
					if pr.GetPromptIndex() != int32(k+1) || pr.GetVoteSkipped() {
						t.Fatalf("results of prompt %d: %v", k+1, pr)
					}
					for _, l := range pr.GetLedger() {
						paid += int(l.GetAmount())
					}
					tb.next(t) // → the next prompt, or standings
				}
				lb := mustLatest(t, tb.tv, "standings", func(m *pb.WordworksServerMessage) bool { return m.GetLeaderboard() != nil }).GetLeaderboard()
				if lb.GetRound() != round || len(lb.GetStandings()) != size {
					t.Fatalf("standings %v", lb)
				}
				tb.next(t) // → the next round, or the end
			}

			fr := mustLatest(t, tb.tv, "the final result", func(m *pb.WordworksServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
			sum := 0
			for _, s := range fr.GetStandings() {
				sum += int(s.GetScore())
				if parts := s.GetVotePoints() + s.GetWinPoints() + s.GetWordPoints() + s.GetTeamPoints(); parts != s.GetScore() {
					t.Errorf("%s: breakdown adds to %d, score %d", s.GetPlayerId(), parts, s.GetScore())
				}
			}
			if sum != paid || len(fr.GetWinnerIds()) == 0 || len(fr.GetGallery()) == 0 {
				t.Errorf("final: scores add to %d (ledger paid %d), winners %v, gallery %d", sum, paid, fr.GetWinnerIds(), len(fr.GetGallery()))
			}
			for i, box := range tb.boxes {
				got := mustLatest(t, box, "the final result", func(m *pb.WordworksServerMessage) bool { return m.GetFinalResult() != nil })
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

func TestElevenPlayersIsOneTooMany(t *testing.T) {
	tb := seat(t, slowManager(t), 11)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "wordworks", nil); err == nil {
		t.Fatal("an 11-player match started")
	}
}

// TestTheClocksAloneFinishAMatch starts a match nobody plays and lets real
// (very short) clocks run it: nobody writes a warm-up, every pool is house
// words, nobody answers, every vote is skipped, and the match still reaches
// its final screen. Nothing may wait on a player forever.
func TestTheClocksAloneFinishAMatch(t *testing.T) {
	ms := time.Millisecond
	tb := seat(t, newManager(t, timings{override: ms, settle: ms}), 3)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "wordworks", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-tb.tv.final:
	case <-time.After(10 * time.Second):
		t.Fatal("the match never finished on its clocks")
	}
	fr := mustLatest(t, tb.tv, "the final result", func(m *pb.WordworksServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
	if fr.GetEndedEarly() || len(fr.GetWinnerIds()) != 0 {
		t.Errorf("an unplayed match: %v", fr)
	}
}

// TestAPhoneThatDropsKeepsItsDraft drops a phone mid-answer, brings it back on
// a new connection, and checks the replay gives it back its pool and the
// draft it had saved, and that the clock then submits that draft.
func TestAPhoneThatDropsKeepsItsDraft(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, slowManager(t), 3)
	if err := tb.m.StartGame(ctx, tb.code, tb.screen.Self.ID, "wordworks", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → warm-up
	tb.warmUp(t, 1)
	tb.next(t) // → pool
	tb.next(t) // → answer
	phone := tb.phones[0]
	yp := mustLatest(t, tb.boxes[0], "a pool", func(m *pb.WordworksServerMessage) bool { return m.GetYourPool() != nil }).GetYourPool()
	draft := []string{yp.GetTiles()[0].GetId(), yp.GetTiles()[1].GetId()}
	if err := tb.send(t, phone.Self.ID, draftMsg(draft...)); err != nil {
		t.Fatal(err)
	}
	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}

	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	mustLatest(t, back, "its pool", func(m *pb.WordworksServerMessage) bool { return m.GetYourPool() != nil })
	yd := mustLatest(t, back, "its draft", func(m *pb.WordworksServerMessage) bool { return m.GetYourDraft() != nil }).GetYourDraft()
	if !slices.Equal(yd.GetTileIds(), draft) {
		t.Errorf("the replay's draft is %v, want %v", yd.GetTileIds(), draft)
	}

	// The clock runs out (the host's Next is the same thing). Only the phone
	// that dropped had a draft saved, so it is the one answer: submitted for
	// it, and with nothing to vote between, straight to the results.
	tb.next(t)
	pr := mustLatest(t, tb.tv, "results", func(m *pb.WordworksServerMessage) bool { return m.GetPromptResults() != nil }).GetPromptResults()
	if len(pr.GetResults()) != 1 || !pr.GetVoteSkipped() {
		t.Fatalf("results %v", pr)
	}
	if r := pr.GetResults()[0]; r.GetAuthorId() != phone.Self.ID || !r.GetAutoSubmitted() {
		t.Errorf("the answer %v is not the dropped phone's draft", r)
	}
}

// TestTheHostLeavingHandsTheControlsOn plays without a main screen: the phone
// that created the room hosts, leaves mid-round, and the next phone can then
// move the match on and pause it.
func TestTheHostLeavingHandsTheControlsOn(t *testing.T) {
	ctx := context.Background()
	m := slowManager(t)
	boxes := []*inbox{{}, {}, {}, {}}
	host, err := m.Create(ctx, "Host", "en", boxes[0])
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{host.Self.ID}
	for i := 1; i < len(boxes); i++ {
		res, err := m.Join(ctx, host.RoomCode, fmt.Sprintf("P%d", i), "en", boxes[i])
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, res.Self.ID)
	}
	send := func(id string, msg *pb.WordworksClientMessage) error {
		data, _ := protojson.Marshal(msg)
		return m.GameAction(ctx, host.RoomCode, id, "wordworks", data)
	}
	if err := m.StartGame(ctx, host.RoomCode, ids[0], "wordworks", nil); err != nil {
		t.Fatal(err)
	}
	if err := send(ids[1], nextMsg); err == nil {
		t.Fatal("a player who is not the host moved the match on")
	}
	if err := m.Leave(ctx, host.RoomCode, ids[0], room.LeaveExplicit); err != nil {
		t.Fatal(err)
	}
	if err := send(ids[1], nextMsg); err != nil {
		t.Fatalf("the new host's Next: %v", err)
	}
	if err := send(ids[1], pauseMsg); err != nil {
		t.Fatalf("the new host's Pause: %v", err)
	}
	if boxes[2].latest(func(m *pb.WordworksServerMessage) bool { return m.GetPaused() != nil }) == nil {
		t.Error("nobody was told the clock stopped")
	}
	intro := mustLatest(t, boxes[1], "the intro", func(m *pb.WordworksServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
	if len(intro.GetPlayerIds()) != 4 {
		t.Errorf("intro %v", intro)
	}
}
