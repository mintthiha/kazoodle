package meltdown

import (
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/meltdown/pb"
)

// The builders below turn state into wire messages. Two rules hold for all of
// them, and they are why each one only reads the fields it does:
//
//   - A broadcast never says who wrote, picked or twisted anything until the
//     round's results.
//   - A private message only tells a player about their own question, picks,
//     task and votes.

func seconds(s *state) int32 {
	return int32(s.shown().Seconds())
}

func roundIntro(s *state) *pb.MeltdownServerMessage {
	kind := pb.RoundKind_ROUND_KIND_TEXT
	if s.isPicture() {
		kind = pb.RoundKind_ROUND_KIND_PICTURE
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_RoundIntro{RoundIntro: &pb.RoundIntro{
		Round:     int32(s.round + 1),
		Rounds:    int32(s.opts.rounds),
		Kind:      kind,
		Doubled:   s.multiplier() > 1,
		Seconds:   seconds(s),
		PlayerIds: slices.Clone(s.present),
	}}}
}

func answerPhase(s *state) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_AnswerPhase{AnswerPhase: &pb.AnswerPhase{
		Round:     int32(s.round + 1),
		Seconds:   seconds(s),
		MaxLength: maxAnswerLength,
	}}}
}

func yourQuestion(s *state, playerID string) *pb.MeltdownServerMessage {
	q, _ := questionByID(s.questions[playerID]) // every id in questions came from the bank
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourQuestion{YourQuestion: &pb.YourQuestion{Text: q.text.in(s.locale)}}}
}

func yourAnswer(text string) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourAnswer{YourAnswer: &pb.YourAnswer{Text: text}}}
}

func pickPhase(s *state) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_PickPhase{PickPhase: &pb.PickPhase{
		Round:   int32(s.round + 1),
		Seconds: seconds(s),
	}}}
}

func yourPictures(s *state, playerID string) *pb.MeltdownServerMessage {
	yp := &pb.YourPictures{}
	for _, id := range s.offers[playerID] {
		if p, ok := pictureByID(id); ok {
			yp.Pictures = append(yp.Pictures, wirePicture(p, s.locale))
		}
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourPictures{YourPictures: yp}}
}

func yourPick(id string) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourPick{YourPick: &pb.YourPick{PictureId: id}}}
}

// phaseProgress is who still here is done with the current phase: done or
// not, never what. Join order, so it reads the same on every screen.
func phaseProgress(s *state) *pb.MeltdownServerMessage {
	out := make([]*pb.PlayerProgress, 0, len(s.present))
	for _, id := range s.present {
		out = append(out, &pb.PlayerProgress{PlayerId: id, Done: s.doneWith(id)})
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_PhaseProgress{PhaseProgress: &pb.PhaseProgress{Players: out}}}
}

func shufflePhase(s *state) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_ShufflePhase{ShufflePhase: &pb.ShufflePhase{
		Round:   int32(s.round + 1),
		Seconds: seconds(s),
	}}}
}

func twistPhase(s *state) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_TwistPhase{TwistPhase: &pb.TwistPhase{
		Round:   int32(s.round + 1),
		Seconds: seconds(s),
	}}}
}

// yourTask is what a player was handed: the words or picture, and what to
// make of them. Never who they came from. nil when they were handed nothing.
func yourTask(s *state, playerID string) *pb.MeltdownServerMessage {
	e, ok := s.taskOf(playerID)
	if !ok {
		return nil
	}
	sc, _ := scenarioByID(e.scenario) // every id on an entry came from scenarioList
	yt := &pb.YourTask{Scenario: wireScenario(sc, s.locale), Answer: e.answer}
	if p, ok := pictureByID(e.picture); ok {
		yt.Picture = wirePicture(p, s.locale)
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourTask{YourTask: yt}}
}

func yourTwist(text string) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourTwist{YourTwist: &pb.YourTwist{Text: text}}}
}

// votePhase is every post, anonymous, in the order shown.
func votePhase(s *state) *pb.MeltdownServerMessage {
	vp := &pb.VotePhase{Round: int32(s.round + 1), Seconds: seconds(s)}
	for _, author := range s.order {
		vp.Posts = append(vp.Posts, wirePost(s.entries[author], s.locale))
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_VotePhase{VotePhase: vp}}
}

// yourBallot tells a voter which post is their own, so their phone can take it
// off the ballot. Their own answer's post stays on it: they may vote for the
// person who twisted their words.
func yourBallot(s *state, playerID string) *pb.MeltdownServerMessage {
	yb := &pb.YourBallot{}
	if task, ok := s.taskOf(playerID); ok {
		yb.OwnPostId = task.post
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourBallot{YourBallot: yb}}
}

// voteProgress is counts only. Who has voted is nobody's business.
func voteProgress(s *state) *pb.MeltdownServerMessage {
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
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_VoteProgress{VoteProgress: &pb.VoteProgress{
		Voted: int32(voted),
		Total: int32(total),
	}}}
}

func yourVote(letter string) *pb.MeltdownServerMessage {
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_YourVote{YourVote: &pb.YourVote{PostId: letter}}}
}

// roundResults reveals the round: every post with who made it, fewest votes
// first so the reveal builds up to the Best Burn.
func roundResults(s *state) *pb.MeltdownServerMessage {
	posts := s.posts()
	// byBurn sorts best first; the reveal wants best last.
	slices.SortStableFunc(posts, func(a, b entry) int { return byBurn(b, a) })
	rr := &pb.RoundResults{
		Round:      int32(s.round + 1),
		Seconds:    seconds(s),
		Multiplier: int32(s.multiplier()),
	}
	for _, e := range posts {
		rr.Results = append(rr.Results, wireResult(e, s.locale))
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_RoundResults{RoundResults: rr}}
}

func leaderboard(s *state) *pb.MeltdownServerMessage {
	lb := &pb.Leaderboard{
		Round:   int32(s.round + 1),
		Rounds:  int32(s.opts.rounds),
		Seconds: seconds(s),
	}
	for _, row := range rankPlayers(s.present, s.ledger) {
		lb.Standings = append(lb.Standings, wireStanding(row))
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_Leaderboard{Leaderboard: lb}}
}

// finalResult reveals the match: the standings, the winners, and the posts
// people liked most.
func finalResult(s *state) *pb.MeltdownServerMessage {
	rows := rankPlayers(s.present, s.ledger)
	fr := &pb.FinalResult{WinnerIds: winners(rows), EndedEarly: s.endedEarly}
	for _, row := range rows {
		fr.Standings = append(fr.Standings, wireStanding(row))
	}
	best := gallery(s.history, galleryMax)
	for _, e := range best {
		fr.Gallery = append(fr.Gallery, wireResult(e, s.locale))
	}
	if len(best) > 0 {
		fr.BestBurn = fr.Gallery[0]
	}
	return &pb.MeltdownServerMessage{Body: &pb.MeltdownServerMessage_FinalResult{FinalResult: fr}}
}

// ── shapes shared by several messages ──

func wireScenario(sc scenario, locale string) *pb.Scenario {
	return &pb.Scenario{
		Id:          sc.id,
		Platform:    sc.platform,
		Site:        sc.site.in(locale),
		Kicker:      sc.kicker.in(locale),
		Instruction: sc.instruction.in(locale),
		Placeholder: sc.placeholder.in(locale),
		Lead:        sc.lead.in(locale),
		MaxLength:   int32(sc.maxLength),
		Stars:       int32(sc.stars),
		Slot:        sc.slot,
	}
}

func wirePicture(p picture, locale string) *pb.Picture {
	out := &pb.Picture{Id: p.id, Sky: p.sky, Ground: p.ground, Alt: p.alt.in(locale)}
	for _, s := range p.stickers {
		out.Stickers = append(out.Stickers, &pb.Sticker{
			Glyph:  s.glyph,
			X:      int32(s.x),
			Y:      int32(s.y),
			Size:   int32(s.size),
			Rotate: int32(s.turn),
			Flip:   s.flip,
		})
	}
	return out
}

// wirePost is an entry as voters see it: what is on it, never who made it.
func wirePost(e entry, locale string) *pb.Post {
	sc, _ := scenarioByID(e.scenario)
	post := &pb.Post{Id: e.post, Scenario: wireScenario(sc, locale), Answer: e.answer, Twist: e.twist}
	if p, ok := pictureByID(e.picture); ok {
		post.Picture = wirePicture(p, locale)
	}
	return post
}

// wireResult is an entry with its makers revealed. Only sent once the round's
// votes are in.
func wireResult(e entry, locale string) *pb.PostResult {
	r := &pb.PostResult{
		Post:          wirePost(e, locale),
		Votes:         int32(e.votes),
		AuthorId:      e.author,
		TwisterId:     e.twister,
		AuthorPoints:  int32(e.authorPoints),
		TwisterPoints: int32(e.twisterPoints),
		BestBurn:      e.best,
		AutoAnswer:    e.auto,
		Round:         int32(e.round + 1),
	}
	if q, ok := questionByID(e.question); ok {
		r.Question = q.text.in(locale)
	}
	return r
}

func wireStanding(row standing) *pb.Standing {
	out := &pb.Standing{
		PlayerId: row.id,
		Score:    int32(row.score),
		Delta:    int32(row.delta),
		Rank:     int32(row.rank),
	}
	for _, pts := range row.rounds {
		out.RoundPoints = append(out.RoundPoints, int32(pts))
	}
	return out
}
