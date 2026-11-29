package encore

import (
	"cmp"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/encore/pb"
)

// The builders below turn state into wire messages. Two rules hold for all of
// them, and they are why each one only reads the fields it does:
//
//   - A score only ever goes to its own player (yourScore), until the final
//     result shows them all.
//   - In the anonymous round no broadcast says who wrote an answer until the
//     vote has closed (answersPhase leaves the author out; challengeResult,
//     sent after the vote, puts it in).
//
// Every slice handed to a message is a fresh copy: messages are marshalled
// later, on the room's goroutine, and must not share storage with the state.

func seconds(s *state) int32 {
	return int32(s.shown().Seconds())
}

func wrap(body any) *pb.EncoreServerMessage {
	m := &pb.EncoreServerMessage{}
	// A type switch: each case both checks which message body holds and gives
	// it to us with that type. TypeScript's narrowing on a union does the
	// same job.
	switch b := body.(type) {
	case *pb.CastingPhase:
		m.Body = &pb.EncoreServerMessage_CastingPhase{CastingPhase: b}
	case *pb.YourProfile:
		m.Body = &pb.EncoreServerMessage_YourProfile{YourProfile: b}
	case *pb.Progress:
		m.Body = &pb.EncoreServerMessage_Progress{Progress: b}
	case *pb.CastReveal:
		m.Body = &pb.EncoreServerMessage_CastReveal{CastReveal: b}
	case *pb.RoundIntro:
		m.Body = &pb.EncoreServerMessage_RoundIntro{RoundIntro: b}
	case *pb.WritePhase:
		m.Body = &pb.EncoreServerMessage_WritePhase{WritePhase: b}
	case *pb.YourAnswer:
		m.Body = &pb.EncoreServerMessage_YourAnswer{YourAnswer: b}
	case *pb.AnswersPhase:
		m.Body = &pb.EncoreServerMessage_AnswersPhase{AnswersPhase: b}
	case *pb.YourEntry:
		m.Body = &pb.EncoreServerMessage_YourEntry{YourEntry: b}
	case *pb.VotePhase:
		m.Body = &pb.EncoreServerMessage_VotePhase{VotePhase: b}
	case *pb.YourVote:
		m.Body = &pb.EncoreServerMessage_YourVote{YourVote: b}
	case *pb.ChallengeResult:
		m.Body = &pb.EncoreServerMessage_ChallengeResult{ChallengeResult: b}
	case *pb.YourScore:
		m.Body = &pb.EncoreServerMessage_YourScore{YourScore: b}
	case *pb.AdvantagePhase:
		m.Body = &pb.EncoreServerMessage_AdvantagePhase{AdvantagePhase: b}
	case *pb.YourAdvantage:
		m.Body = &pb.EncoreServerMessage_YourAdvantage{YourAdvantage: b}
	case *pb.EliminationVotePhase:
		m.Body = &pb.EncoreServerMessage_EliminationVotePhase{EliminationVotePhase: b}
	case *pb.YourEliminationVote:
		m.Body = &pb.EncoreServerMessage_YourEliminationVote{YourEliminationVote: b}
	case *pb.EliminationResult:
		m.Body = &pb.EncoreServerMessage_EliminationResult{EliminationResult: b}
	case *pb.GoodbyePhase:
		m.Body = &pb.EncoreServerMessage_GoodbyePhase{GoodbyePhase: b}
	case *pb.YourGoodbye:
		m.Body = &pb.EncoreServerMessage_YourGoodbye{YourGoodbye: b}
	case *pb.Reentry:
		m.Body = &pb.EncoreServerMessage_Reentry{Reentry: b}
	case *pb.FinalResult:
		m.Body = &pb.EncoreServerMessage_FinalResult{FinalResult: b}
	case *pb.FinaleVotePhase:
		m.Body = &pb.EncoreServerMessage_FinaleVotePhase{FinaleVotePhase: b}
	case *pb.YourFinaleVote:
		m.Body = &pb.EncoreServerMessage_YourFinaleVote{YourFinaleVote: b}
	case *pb.VictorySpeech:
		m.Body = &pb.EncoreServerMessage_VictorySpeech{VictorySpeech: b}
	default:
		// Only this file calls wrap, with the bodies above: anything else is
		// a bug caught by the tests, not something a player can cause.
		panic("encore: wrap: unknown body")
	}
	return m
}

func wireContestant(id string, c contestant) *pb.Contestant {
	l, _ := lookByID(c.lookID) // every look id came from the catalogue
	return &pb.Contestant{
		PlayerId:      id,
		Name:          c.name,
		Tag:           c.tag,
		Look:          l.Emoji,
		Version:       int32(c.version),
		PreviousNames: slices.Clone(c.previous),
	}
}

// contestants is the current cast of these players, in their order.
func contestants(s *state, ids []string) []*pb.Contestant {
	out := make([]*pb.Contestant, 0, len(ids))
	for _, id := range ids {
		if c, ok := s.cast[id]; ok {
			out = append(out, wireContestant(id, c))
		}
	}
	return out
}

func castingPhase(s *state) *pb.EncoreServerMessage {
	cp := &pb.CastingPhase{
		Seconds:      seconds(s),
		PlayerIds:    slices.Clone(s.present),
		Tags:         slices.Clone(s.tagOffers),
		MaxTagLength: maxTagLength,
		Rounds:       int32(len(season)),
	}
	for _, l := range content.Looks {
		cp.Looks = append(cp.Looks, &pb.Look{Id: l.ID, Emoji: l.Emoji})
	}
	return wrap(cp)
}

func yourProfile(p profile) *pb.EncoreServerMessage {
	return wrap(&pb.YourProfile{Tag: p.tag, LookId: p.lookID})
}

// progress is who the current phase waits on and whether each is done: done
// or not, never what.
func progress(s *state) *pb.EncoreServerMessage {
	waited := s.waitedOn()
	out := make([]*pb.PlayerProgress, 0, len(waited))
	for _, id := range waited {
		out = append(out, &pb.PlayerProgress{PlayerId: id, Done: s.doneWith(id)})
	}
	return wrap(&pb.Progress{Players: out})
}

func castReveal(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.CastReveal{Seconds: seconds(s), Contestants: contestants(s, s.present)})
}

func roundIntro(s *state) *pb.EncoreServerMessage {
	ch := season[s.round]
	ri := &pb.RoundIntro{
		Round:     int32(s.round + 1),
		Rounds:    int32(len(season)),
		Kind:      ch.kind,
		Seconds:   seconds(s),
		Prompt:    s.prompt,
		MaxLength: int32(ch.maxLength),
		PlayerIds: slices.Clone(s.players),
		Swaps:     int32(s.skips),
	}
	for _, w := range s.pairOrder {
		ri.Pairs = append(ri.Pairs, &pb.Pair{PlayerId: w, PartnerId: s.pairs[w]})
	}
	return wrap(ri)
}

func writePhase(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.WritePhase{Seconds: seconds(s)})
}

func yourAnswer(text, target string) *pb.EncoreServerMessage {
	return wrap(&pb.YourAnswer{Text: text, TargetId: target})
}

// anonymous reports whether this round hides who wrote what until the vote
// is over.
func (s *state) anonymous() bool {
	return season[s.round].kind == pb.RoundKind_ROUND_KIND_ANONYMOUS
}

// accusation reports whether this round's answers each accuse someone.
func (s *state) accusation() bool {
	return season[s.round].kind == pb.RoundKind_ROUND_KIND_ACCUSATION
}

func answersPhase(s *state) *pb.EncoreServerMessage {
	ap := &pb.AnswersPhase{Seconds: seconds(s)}
	for _, a := range s.answers {
		// The target is public in every round: an accusation names who it
		// is about. Only the author is ever hidden.
		w := &pb.Answer{Id: a.id, Text: a.text, TargetId: a.target}
		if !s.anonymous() {
			w.AuthorId = a.author
		}
		ap.Answers = append(ap.Answers, w)
	}
	return wrap(ap)
}

func yourEntry(answerID string) *pb.EncoreServerMessage {
	return wrap(&pb.YourEntry{AnswerId: answerID})
}

func votePhase(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.VotePhase{Seconds: seconds(s)})
}

func yourVote(answerID string) *pb.EncoreServerMessage {
	return wrap(&pb.YourVote{AnswerId: answerID})
}

func challengeResult(s *state) *pb.EncoreServerMessage {
	cr := &pb.ChallengeResult{
		Seconds:     seconds(s),
		WinnerIds:   slices.Clone(s.winners),
		VoteSkipped: s.voteSkipped,
		Drawn:       s.winnerDrawn,
		BonusIds:    slices.Clone(s.bonus),
	}
	if len(s.winners) > 0 {
		cr.Advantage = s.advantage()
	}
	for _, a := range s.answers {
		cr.Results = append(cr.Results, &pb.AnswerResult{AnswerId: a.id, AuthorId: a.author, Votes: int32(s.answerVotes[a.id])})
	}
	return wrap(cr)
}

func yourScore(n scoreNews) *pb.EncoreServerMessage {
	return wrap(&pb.YourScore{Score: int32(n.score), Delta: int32(n.delta), Reason: n.reason})
}

func advantagePhase(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.AdvantagePhase{Seconds: seconds(s), Advantage: s.advantage(), HolderIds: s.holderOrder()})
}

func yourAdvantage(s *state, holder string) *pb.EncoreServerMessage {
	return wrap(&pb.YourAdvantage{Advantage: s.advantage(), TargetId: s.holders[holder]})
}

func elimVotePhase(s *state) *pb.EncoreServerMessage {
	ev := &pb.EliminationVotePhase{
		Seconds:      seconds(s),
		CandidateIds: slices.Clone(s.candidates),
		ProtectedIds: slices.Clone(s.protected),
		BlockedIds:   slices.Clone(s.blocked),
		Runoff:       s.runoff,
	}
	for _, p := range s.plays {
		ev.Plays = append(ev.Plays, &pb.AdvantagePlay{PlayerId: p.holder, Advantage: s.advantage(), TargetId: p.target})
	}
	return wrap(ev)
}

func yourElimVote(target string) *pb.EncoreServerMessage {
	return wrap(&pb.YourEliminationVote{PlayerId: target})
}

// wireTallies lists the contestants with votes, most first, ties in join
// order.
func wireTallies(counts map[string]int, order []string) []*pb.Tally {
	var out []*pb.Tally
	for _, id := range order {
		if n := counts[id]; n > 0 {
			out = append(out, &pb.Tally{PlayerId: id, Votes: int32(n)})
		}
	}
	slices.SortStableFunc(out, func(a, b *pb.Tally) int { return cmp.Compare(b.Votes, a.Votes) })
	return out
}

func elimResult(s *state) *pb.EncoreServerMessage {
	er := &pb.EliminationResult{
		Seconds:      seconds(s),
		Tallies:      wireTallies(s.firstTally, s.players),
		EliminatedId: s.eliminated,
		Drawn:        s.drawn,
		ProtectedIds: slices.Clone(s.protected),
	}
	if s.runoffTally != nil {
		er.RunoffTallies = wireTallies(s.runoffTally, s.players)
	}
	return wrap(er)
}

func goodbyePhase(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.GoodbyePhase{Seconds: seconds(s), PlayerId: s.eliminated, MaxLength: maxGoodbyeLength})
}

func yourGoodbye(text string) *pb.EncoreServerMessage {
	return wrap(&pb.YourGoodbye{Text: text})
}

func reentry(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.Reentry{
		Seconds:  seconds(s),
		PlayerId: s.eliminated,
		Goodbye:  s.goodbye,
		Before:   wireContestant(s.eliminated, s.before),
		After:    wireContestant(s.eliminated, s.after),
	})
}

func finaleVotePhase(s *state) *pb.EncoreServerMessage {
	return wrap(&pb.FinaleVotePhase{
		Seconds:       seconds(s),
		Contestants:   contestants(s, s.present),
		PointsPerVote: int32(scoring.finaleVote),
	})
}

func yourFinaleVote(target string) *pb.EncoreServerMessage {
	return wrap(&pb.YourFinaleVote{PlayerId: target})
}

func victorySpeech(playerID, text string) *pb.EncoreServerMessage {
	return wrap(&pb.VictorySpeech{PlayerId: playerID, Text: text})
}

func finalResult(s *state) *pb.EncoreServerMessage {
	rows := s.standings()
	fr := &pb.FinalResult{
		WinnerIds:       winners(rows),
		EndedEarly:      s.endedEarly,
		Contestants:     contestants(s, s.present),
		FinaleVotes:     wireTallies(s.finaleTally, s.roster),
		MaxSpeechLength: maxSpeechLength,
	}
	for _, r := range rows {
		fr.Standings = append(fr.Standings, &pb.Standing{PlayerId: r.id, Score: int32(r.score), Rank: int32(r.rank), Recasts: int32(r.recasts)})
	}
	return wrap(fr)
}
