package meltdown

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
	"github.com/mintthiha/party-games/server/internal/protocol"
	"github.com/mintthiha/party-games/server/internal/room"
)

// These tests run Internet Meltdown inside the real room manager: real room
// goroutines, real joins, a main screen, and several tables at once. Every
// phone only knows what it was sent, the way a real client does: it answers
// the question it was asked, twists the words it was handed, and votes on the
// posts it was shown.
//
// Nothing here sleeps. A Manager call returns only after the room goroutine
// has handled the command and called Send for every effect, so by the time
// GameAction returns, every message it caused is already in the inboxes
// below. The phase clocks are an hour long so no real timer fires mid-test;
// the host moves phases on with HostNext instead. The one test about real
// clocks waits on a channel, with a deadline.

// inbox is a Sender that keeps every Internet Meltdown message it is sent. The
// room goroutine writes and the test goroutine reads, so a mutex guards the
// slice.
type inbox struct {
	mu   sync.Mutex
	msgs []*pb.MeltdownServerMessage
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
	var msg pb.MeltdownServerMessage
	if err := protojson.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	b.msgs = append(b.msgs, &msg)
	if msg.GetFinalResult() != nil && b.final != nil {
		b.once.Do(func() { close(b.final) })
	}
}

// latest is the newest message matching pick, or nil.
func (b *inbox) latest(pick func(*pb.MeltdownServerMessage) bool) *pb.MeltdownServerMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.msgs) - 1; i >= 0; i-- {
		if pick(b.msgs[i]) {
			return b.msgs[i]
		}
	}
	return nil
}

func mustLatest(t *testing.T, b *inbox, what string, pick func(*pb.MeltdownServerMessage) bool) *pb.MeltdownServerMessage {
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

func (tb *table) send(t *testing.T, playerID string, msg *pb.MeltdownClientMessage) error {
	t.Helper()
	data, err := protojson.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return tb.m.GameAction(context.Background(), tb.code, playerID, "meltdown", data)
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
	pp := mustLatest(t, tb.tv, "progress", func(m *pb.MeltdownServerMessage) bool { return m.GetPhaseProgress() != nil }).GetPhaseProgress()
	for _, row := range pp.GetPlayers() {
		if !row.GetDone() {
			t.Fatalf("%s is not done: %v", row.GetPlayerId(), pp)
		}
	}
}

// playRound plays one round from its intro to its standings, every phone at
// once. Every phone votes for the first post on the ballot that is not its
// own. It returns the round's results.
func (tb *table) playRound(t *testing.T) *pb.RoundResults {
	t.Helper()
	intro := mustLatest(t, tb.tv, "an intro", func(m *pb.MeltdownServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
	tb.next(t) // intro → answer or pick

	if intro.GetKind() == pb.RoundKind_ROUND_KIND_PICTURE {
		tb.everyone(t, func(i int, id string) error {
			yp := mustLatest(t, tb.boxes[i], "pictures", func(m *pb.MeltdownServerMessage) bool { return m.GetYourPictures() != nil }).GetYourPictures()
			return tb.send(t, id, pickMsg(yp.GetPictures()[i%2].GetId()))
		})
	} else {
		tb.everyone(t, func(i int, id string) error {
			mustLatest(t, tb.boxes[i], "a question", func(m *pb.MeltdownServerMessage) bool { return m.GetYourQuestion() != nil })
			return tb.send(t, id, answerMsg(fmt.Sprintf("words of player %d, round %d", i, intro.GetRound())))
		})
	}
	tb.allDoneOnTV(t)
	tb.next(t) // → shuffle
	tb.next(t) // → twist

	tb.everyone(t, func(i int, id string) error {
		task := mustLatest(t, tb.boxes[i], "a task", func(m *pb.MeltdownServerMessage) bool { return m.GetYourTask() != nil }).GetYourTask()
		mine := fmt.Sprintf("player %d, round %d", i, intro.GetRound())
		if strings.Contains(task.GetAnswer(), mine) {
			return fmt.Errorf("player %d was handed their own words", i)
		}
		return tb.send(t, id, twistMsg(fmt.Sprintf("twist %d", i)))
	})
	tb.allDoneOnTV(t)
	tb.next(t) // → vote

	vp := mustLatest(t, tb.tv, "the vote", func(m *pb.MeltdownServerMessage) bool { return m.GetVotePhase() != nil }).GetVotePhase()
	if len(vp.GetPosts()) != len(tb.phones) {
		t.Fatalf("%d posts for %d players", len(vp.GetPosts()), len(tb.phones))
	}
	tb.everyone(t, func(i int, id string) error {
		own := mustLatest(t, tb.boxes[i], "a ballot", func(m *pb.MeltdownServerMessage) bool { return m.GetYourBallot() != nil }).GetYourBallot().GetOwnPostId()
		// Trying to vote for your own post is refused, and costs nothing.
		if err := tb.send(t, id, voteMsg(own)); err == nil {
			return fmt.Errorf("player %d voted for their own post", i)
		}
		for _, post := range vp.GetPosts() {
			if post.GetId() != own {
				return tb.send(t, id, voteMsg(post.GetId()))
			}
		}
		return fmt.Errorf("player %d had nothing to vote for", i)
	})
	prog := mustLatest(t, tb.tv, "vote progress", func(m *pb.MeltdownServerMessage) bool { return m.GetVoteProgress() != nil }).GetVoteProgress()
	if prog.GetVoted() != prog.GetTotal() || int(prog.GetTotal()) != len(tb.phones) {
		t.Fatalf("%d of %d voted", prog.GetVoted(), prog.GetTotal())
	}
	tb.next(t) // → results
	rr := mustLatest(t, tb.tv, "results", func(m *pb.MeltdownServerMessage) bool { return m.GetRoundResults() != nil }).GetRoundResults()
	tb.next(t) // → standings
	return rr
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
	games.Register("meltdown", &Game{seed: func() uint64 { return 7 }, times: times})
	return room.NewManager(ctx, games)
}

// TestWholeMatchesInRealRooms plays a default match (three text rounds and the
// picture round) at each table size the spec asks for, all four tables side
// by side on one Manager.
func TestWholeMatchesInRealRooms(t *testing.T) {
	m := slowManager(t)
	for _, size := range []int{3, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d players", size), func(t *testing.T) {
			t.Parallel()
			tb := seat(t, m, size)
			if err := m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "meltdown", nil); err != nil {
				t.Fatalf("StartGame: %v", err)
			}
			intro := mustLatest(t, tb.tv, "the intro", func(m *pb.MeltdownServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
			if len(intro.GetPlayerIds()) != size {
				t.Fatalf("%d players dealt in, want %d (the screen must not be one)", len(intro.GetPlayerIds()), size)
			}

			total := 0
			for round := 1; round <= defaultRounds; round++ {
				rr := tb.playRound(t)
				// Every phone voted, so the round paid out at least a vote
				// per player at the twister's and author's rates.
				paid := 0
				for _, r := range rr.GetResults() {
					paid += int(r.GetTwisterPoints() + r.GetAuthorPoints())
				}
				if floor := size * (pointsPerVoteTwister + pointsPerVoteAuthor) * int(rr.GetMultiplier()); paid < floor {
					t.Errorf("round %d paid %d, want at least %d", round, paid, floor)
				}
				if (round == defaultRounds) != (rr.GetMultiplier() == 2) {
					t.Errorf("round %d multiplier %d", round, rr.GetMultiplier())
				}
				total += paid
				tb.next(t) // standings → next round, or the end
			}

			fr := mustLatest(t, tb.tv, "the final result", func(m *pb.MeltdownServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
			sum := 0
			for _, s := range fr.GetStandings() {
				sum += int(s.GetScore())
			}
			if sum != total || len(fr.GetStandings()) != size || len(fr.GetWinnerIds()) == 0 || fr.GetBestBurn() == nil {
				t.Errorf("final: scores add to %d (paid %d), %d standings, winners %v", sum, total, len(fr.GetStandings()), fr.GetWinnerIds())
			}
			for i, box := range tb.boxes {
				got := mustLatest(t, box, "the final result", func(m *pb.MeltdownServerMessage) bool { return m.GetFinalResult() != nil })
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
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "meltdown", nil); err == nil {
		t.Fatal("a 13-player match started")
	}
}

// TestTheClocksAloneFinishAMatch starts a match nobody plays and lets real
// (very short) clocks run it: every answer gets a fallback, no twist is
// written, every round skips its vote, and the match still reaches its final
// screen. Nothing may wait on a player forever.
func TestTheClocksAloneFinishAMatch(t *testing.T) {
	ms := time.Millisecond
	tb := seat(t, newManager(t, timings{override: ms, settle: ms}), 3)
	if err := tb.m.StartGame(context.Background(), tb.code, tb.screen.Self.ID, "meltdown", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-tb.tv.final:
	case <-time.After(10 * time.Second):
		t.Fatal("the match never finished on its clocks")
	}
	fr := mustLatest(t, tb.tv, "the final result", func(m *pb.MeltdownServerMessage) bool { return m.GetFinalResult() != nil }).GetFinalResult()
	if fr.GetEndedEarly() || len(fr.GetWinnerIds()) != 0 {
		t.Errorf("an unplayed match: %v", fr)
	}
}

// TestAPhoneThatDropsPicksUpWhereItLeftOff drops a phone after it answered,
// brings it back on a new connection, and checks it is told what it had sent
// and cannot send it again.
func TestAPhoneThatDropsPicksUpWhereItLeftOff(t *testing.T) {
	ctx := context.Background()
	tb := seat(t, slowManager(t), 3)
	if err := tb.m.StartGame(ctx, tb.code, tb.screen.Self.ID, "meltdown", nil); err != nil {
		t.Fatal(err)
	}
	tb.next(t) // → answer
	phone := tb.phones[0]
	if err := tb.send(t, phone.Self.ID, answerMsg("my answer")); err != nil {
		t.Fatal(err)
	}
	if err := tb.m.Disconnect(ctx, tb.code, phone.Self.ID, tb.boxes[0]); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	// The round goes on without it.
	if err := tb.send(t, tb.phones[1].Self.ID, answerMsg("meanwhile")); err != nil {
		t.Fatal(err)
	}

	back := &inbox{}
	if _, err := tb.m.Resume(ctx, tb.code, phone.SessionToken, back); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	mustLatest(t, back, "its question", func(m *pb.MeltdownServerMessage) bool { return m.GetYourQuestion() != nil })
	ya := mustLatest(t, back, "its answer", func(m *pb.MeltdownServerMessage) bool { return m.GetYourAnswer() != nil }).GetYourAnswer()
	if ya.GetText() != "my answer" {
		t.Errorf("the replay says %q", ya.GetText())
	}
	pp := mustLatest(t, back, "progress", func(m *pb.MeltdownServerMessage) bool { return m.GetPhaseProgress() != nil }).GetPhaseProgress()
	if !pp.GetPlayers()[1].GetDone() {
		t.Errorf("the replay missed what happened while it was away: %v", pp)
	}
	// The same answer resent — a phone retrying after the drop — is refused.
	if err := tb.send(t, phone.Self.ID, answerMsg("my answer")); err == nil {
		t.Error("an answer was taken twice")
	}
}

// TestTheHostLeavingHandsTheControlsOn plays without a main screen: the phone
// that created the room hosts, leaves mid-round, and the next phone can then
// move the match on.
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
	send := func(id string, msg *pb.MeltdownClientMessage) error {
		data, _ := protojson.Marshal(msg)
		return m.GameAction(ctx, host.RoomCode, id, "meltdown", data)
	}
	if err := m.StartGame(ctx, host.RoomCode, ids[0], "meltdown", nil); err != nil {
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
	ap := boxes[1].latest(func(m *pb.MeltdownServerMessage) bool { return m.GetAnswerPhase() != nil })
	intro := mustLatest(t, boxes[1], "the intro", func(m *pb.MeltdownServerMessage) bool { return m.GetRoundIntro() != nil }).GetRoundIntro()
	if ap == nil || len(intro.GetPlayerIds()) != 4 {
		t.Errorf("answering did not open for the three left (intro %v)", intro)
	}
}
