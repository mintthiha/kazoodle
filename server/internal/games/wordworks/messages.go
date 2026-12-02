package wordworks

import (
	"math"
	"slices"
	"time"

	"github.com/mintthiha/party-games/server/internal/games/wordworks/pb"
)

// The builders below turn state into wire messages. Three rules hold for all
// of them, and they are why each one only reads the fields it does:
//
//   - A broadcast never says who wrote an answer before its results, unless
//     the host turned anonymity off.
//   - Nobody is told whose words are in a pool, their own included, until
//     the results show which words an answer used.
//   - A private message only tells a player about their own warm-ups, pool,
//     draft, answer and vote.

// secs is a duration as whole seconds for a phone's countdown, rounded up so
// a clock with half a second left still shows 1.
func secs(d time.Duration) int32 {
	return int32(math.Ceil(d.Seconds()))
}

func roundIntro(s *state) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_RoundIntro{RoundIntro: &pb.RoundIntro{
		Round:     int32(s.round + 1),
		Rounds:    rounds,
		Category:  wireCategory(s.category()),
		Prompts:   int32(len(s.prompts)),
		Seconds:   secs(s.shown()),
		PlayerIds: slices.Clone(s.present),
		Restarts:  int32(s.roundRestarts),
	}}}
}

func warmupPhase(s *state) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_WarmupPhase{WarmupPhase: &pb.WarmupPhase{
		Round:     int32(s.round + 1),
		Seconds:   secs(s.shown()),
		MinWords:  int32(s.opts.minWords),
		MaxWords:  maxWarmupWords,
		MaxLength: maxWarmupLength,
	}}}
}

func yourWarmup(s *state, playerID string) *pb.WordworksServerMessage {
	yw := &pb.YourWarmup{}
	for _, id := range s.warmups[playerID] {
		yw.Prompts = append(yw.Prompts, promptText(id, s.locale))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourWarmup{YourWarmup: yw}}
}

func yourResponse(index int, text string) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourResponse{YourResponse: &pb.YourResponse{Index: int32(index), Text: text}}}
}

// phaseProgress is who still here is done with the warm-up or answer: done or
// not, never what. Join order, so it reads the same on every screen.
func phaseProgress(s *state) *pb.WordworksServerMessage {
	out := make([]*pb.PlayerProgress, 0, len(s.present))
	for _, id := range s.present {
		out = append(out, &pb.PlayerProgress{PlayerId: id, Done: s.doneWith(id)})
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_PhaseProgress{PhaseProgress: &pb.PhaseProgress{Players: out}}}
}

func poolPhase(s *state) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_PoolPhase{PoolPhase: &pb.PoolPhase{
		Round:   int32(s.round + 1),
		Seconds: secs(s.shown()),
		Words:   slices.Clone(s.words),
	}}}
}

func answerPhase(s *state) *pb.WordworksServerMessage {
	ap := &pb.AnswerPhase{
		Round:       int32(s.round + 1),
		PromptIndex: int32(s.prompt + 1),
		Prompts:     int32(len(s.prompts)),
		Prompt:      promptText(s.currentPrompt(), s.locale),
		Category:    wireCategory(s.category()),
		Seconds:     secs(s.shown()),
		MinTiles:    int32(s.opts.minTiles),
		MaxTiles:    int32(s.opts.maxTiles),
		MaxHelpers:  maxHelpers,
		AutoSubmit:  s.opts.autoSubmit,
	}
	if len(s.helpers) == 0 {
		ap.MaxHelpers = 0
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_AnswerPhase{AnswerPhase: ap}}
}

// yourPool is a player's tiles without their owners, the helpers, and what
// they have already spent this round.
func yourPool(s *state, playerID string) *pb.WordworksServerMessage {
	yp := &pb.YourPool{}
	for _, id := range s.pools[playerID] {
		yp.Tiles = append(yp.Tiles, wireTile(s.tiles[id], false))
		if s.spent[spentKey{playerID, id}] {
			yp.SpentIds = append(yp.SpentIds, id)
		}
	}
	for _, id := range s.helpers {
		yp.Helpers = append(yp.Helpers, wireTile(s.tiles[id], false))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourPool{YourPool: yp}}
}

func yourDraft(ids []string) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourDraft{YourDraft: &pb.YourDraft{TileIds: slices.Clone(ids)}}}
}

func yourAnswer(a answer) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourAnswer{YourAnswer: &pb.YourAnswer{
		TileIds: slices.Clone(a.tiles),
		Text:    a.text,
		Auto:    a.auto,
	}}}
}

// votePhase is every answer, in the order shown; anonymous unless the host
// said otherwise.
func votePhase(s *state) *pb.WordworksServerMessage {
	vp := &pb.VotePhase{
		Round:          int32(s.round + 1),
		PromptIndex:    int32(s.prompt + 1),
		Prompt:         promptText(s.currentPrompt(), s.locale),
		Seconds:        secs(s.shown()),
		ChangesAllowed: s.opts.voteChanges,
	}
	for _, author := range s.order {
		vp.Answers = append(vp.Answers, wireAnswer(s, s.answers[author], s.opts.named, false))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_VotePhase{VotePhase: vp}}
}

// yourBallot tells a voter which answer is their own, so their phone can take
// it off the ballot.
func yourBallot(s *state, playerID string) *pb.WordworksServerMessage {
	yb := &pb.YourBallot{}
	if a, ok := s.answers[playerID]; ok {
		yb.OwnAnswerId = a.letter
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourBallot{YourBallot: yb}}
}

// voteProgress is counts only. Who has voted, and for what, is nobody's
// business until the results.
func voteProgress(s *state) *pb.WordworksServerMessage {
	voted, total := 0, 0
	for _, id := range s.voters {
		if !s.isPresent(id) {
			continue
		}
		total++
		if _, ok := s.votes[id]; ok {
			voted++
		}
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_VoteProgress{VoteProgress: &pb.VoteProgress{Voted: int32(voted), Total: int32(total)}}}
}

func yourVote(letter string) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_YourVote{YourVote: &pb.YourVote{AnswerId: letter}}}
}

// promptResults reveals one prompt: every answer with its author, its voters,
// whose words it used and what everyone earned, fewest votes first.
func promptResults(s *state) *pb.WordworksServerMessage {
	pr := &pb.PromptResults{
		Round:       int32(s.round + 1),
		PromptIndex: int32(s.prompt + 1),
		Prompts:     int32(len(s.prompts)),
		Prompt:      promptText(s.currentPrompt(), s.locale),
		Seconds:     secs(s.shown()),
		VoteSkipped: s.skipped,
	}
	for _, a := range s.results {
		pr.Results = append(pr.Results, wireResult(s, a))
	}
	for _, l := range s.paid {
		pr.Ledger = append(pr.Ledger, wireLine(l))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_PromptResults{PromptResults: pr}}
}

func leaderboard(s *state) *pb.WordworksServerMessage {
	lb := &pb.Leaderboard{Round: int32(s.round + 1), Rounds: rounds, Seconds: secs(s.shown())}
	for _, row := range rankPlayers(s.roster, s.present, s.ledger, s.round) {
		lb.Standings = append(lb.Standings, wireStanding(row))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_Leaderboard{Leaderboard: lb}}
}

// finalResult reveals the match: the standings with every score broken down,
// the winners, and the answers people liked most.
func finalResult(s *state) *pb.WordworksServerMessage {
	rows := rankPlayers(s.roster, s.present, s.ledger, s.round)
	fr := &pb.FinalResult{WinnerIds: winners(rows), EndedEarly: s.endedEarly}
	for _, row := range rows {
		fr.Standings = append(fr.Standings, wireStanding(row))
	}
	for _, a := range gallery(s.history, galleryMax) {
		fr.Gallery = append(fr.Gallery, wireResult(s, a))
	}
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_FinalResult{FinalResult: fr}}
}

func paused(left time.Duration) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_Paused{Paused: &pb.Paused{Seconds: secs(left)}}}
}

func resumed(left time.Duration) *pb.WordworksServerMessage {
	return &pb.WordworksServerMessage{Body: &pb.WordworksServerMessage_Resumed{Resumed: &pb.Resumed{Seconds: secs(left)}}}
}

// ── shapes shared by several messages ──

// wireTile is a tile as the wire carries it. owned says whether to tell
// whose it is, which only results do.
func wireTile(t tile, owned bool) *pb.Tile {
	out := &pb.Tile{Id: t.id, Text: t.text, Kind: t.kind}
	if owned {
		out.SourceId = t.source
	}
	return out
}

// wireAnswer is an answer as shown. named adds its author; owned adds whose
// each tile is. Tiles from an earlier round (the final screen's gallery) are
// no longer in the round's tile map, so a gallery answer is shown as its text
// alone.
func wireAnswer(s *state, a answer, named, owned bool) *pb.Answer {
	out := &pb.Answer{Id: a.letter, Text: a.text}
	if named {
		out.AuthorId = a.author
	}
	if a.round != s.round {
		return out
	}
	for _, id := range a.tiles {
		out.Tiles = append(out.Tiles, wireTile(s.tiles[id], owned))
	}
	return out
}

// wireResult is an answer with everything about it revealed. Only sent once
// its prompt's votes are in.
func wireResult(s *state, a answer) *pb.AnswerResult {
	r := &pb.AnswerResult{
		Answer:        wireAnswer(s, a, true, true),
		AuthorId:      a.author,
		Votes:         int32(a.votes),
		VoterIds:      slices.Clone(a.voters),
		AuthorPoints:  int32(a.authorPoints),
		Winner:        a.winner,
		TeamBonus:     a.team,
		AutoSubmitted: a.auto,
		Prompt:        promptText(a.prompt, s.locale),
		Round:         int32(a.round + 1),
	}
	for _, c := range a.contributions {
		r.Contributions = append(r.Contributions, &pb.Contribution{
			PlayerId: c.player,
			Tiles:    int32(c.tiles),
			Points:   int32(c.points),
		})
	}
	return r
}

func wireLine(l line) *pb.ScoreEvent {
	return &pb.ScoreEvent{
		PlayerId: l.player,
		Amount:   int32(l.amount),
		Reason:   l.reason,
		AnswerId: l.answer,
		VoterId:  l.voter,
	}
}

func wireStanding(row standing) *pb.Standing {
	return &pb.Standing{
		PlayerId:   row.id,
		Score:      int32(row.score),
		Delta:      int32(row.delta),
		Rank:       int32(row.rank),
		VotePoints: int32(row.votes),
		WinPoints:  int32(row.wins),
		WordPoints: int32(row.words),
		TeamPoints: int32(row.team),
		Left:       row.left,
	}
}
