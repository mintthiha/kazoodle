package shirts

import (
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

// The builders below turn state into wire messages. Two rules hold for all of
// them, and they are why each one only reads the fields it does:
//
//   - A broadcast never says who made a shirt that is still in play, or who
//     drew or wrote any card that has not been printed and knocked out yet.
//   - A private message only tells a player about themselves.

func seconds(s *state) int32 {
	return int32(s.shown().Seconds())
}

func roundIntro(s *state) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_RoundIntro{RoundIntro: &pb.RoundIntro{
		Round:     int32(s.round + 1),
		Rounds:    int32(s.rounds),
		Final:     s.isFinal(),
		Seconds:   seconds(s),
		PlayerIds: slices.Clone(s.present),
	}}}
}

func drawPhase(s *state) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_DrawPhase{DrawPhase: &pb.DrawPhase{
		Round:       int32(s.round + 1),
		Count:       int32(s.plan().drawings),
		Seconds:     seconds(s),
		SecondsEach: int32(s.times.perDrawing.Seconds()),
	}}}
}

// yourDrawing tells a player how many drawings are in and what they might
// draw next. accepted is the drawing just taken, or nil as the phase opens.
func yourDrawing(s *state, playerID string, accepted *pb.Drawing) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_YourDrawing{YourDrawing: &pb.YourDrawing{
		Done:    int32(s.drawn[playerID]),
		Ideas:   ideasFor(s, playerID),
		Drawing: accepted,
	}}}
}

// ideasFor deals each player different drawing ideas for the round. A
// shuffle of the whole list, cut into consecutive runs by seat, so two players
// only share an idea when the table needs more ideas than the list has.
func ideasFor(s *state, playerID string) []string {
	seat := slices.Index(s.roster, playerID)
	if seat < 0 {
		return nil
	}
	perm := s.rng(rngIdeas).Perm(len(ideas))
	n := s.plan().drawings
	out := make([]string, n)
	for i := range out {
		out[i] = ideas[perm[(seat*n+i)%len(perm)]]
	}
	return out
}

func sloganPhase(s *state) *pb.ShirtsServerMessage {
	p := s.plan()
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_SloganPhase{SloganPhase: &pb.SloganPhase{
		Round:     int32(s.round + 1),
		Min:       int32(p.sloganMin),
		Max:       int32(p.sloganMax),
		Seconds:   seconds(s),
		MaxLength: maxSloganLength,
	}}}
}

func yourSlogan(s *state, playerID string) *pb.ShirtsServerMessage {
	var texts []string
	for _, id := range s.written[playerID] {
		texts = append(texts, s.slogans[id].text)
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_YourSlogan{YourSlogan: &pb.YourSlogan{
		Texts: texts,
		Done:  s.doneWrite[playerID],
	}}}
}

// phaseProgress is how far each player still here has got: counts, never
// content. Join order, so it reads the same on every screen.
func phaseProgress(s *state) *pb.ShirtsServerMessage {
	out := make([]*pb.Progress, 0, len(s.present))
	for _, id := range s.present {
		row := &pb.Progress{PlayerId: id}
		switch s.phase {
		case phaseDraw:
			row.Count = int32(s.drawn[id])
			row.Done = s.drawn[id] >= s.plan().drawings
		case phaseSlogans:
			row.Count = int32(len(s.written[id]))
			row.Done = s.doneWrite[id]
		case phaseDesign:
			if _, ok := s.designed[id]; ok {
				row.Count = 1
			}
			row.Done = s.designDone(id)
		}
		out = append(out, row)
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_PhaseProgress{PhaseProgress: &pb.PhaseProgress{Players: out}}}
}

func designPhase(s *state) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_DesignPhase{DesignPhase: &pb.DesignPhase{
		Round:     int32(s.round + 1),
		Seconds:   seconds(s),
		MaxLength: maxSloganLength,
	}}}
}

// yourHand is one player's dealt cards, without saying who made them.
func yourHand(s *state, playerID string) *pb.ShirtsServerMessage {
	h := s.hands[playerID]
	yh := &pb.YourHand{}
	for _, id := range h.art {
		yh.Drawings = append(yh.Drawings, &pb.DrawingCard{Id: id, Drawing: s.art[id].drawing})
	}
	for _, id := range h.slogans {
		yh.Slogans = append(yh.Slogans, &pb.SloganCard{Id: id, Text: s.slogans[id].text})
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_YourHand{YourHand: yh}}
}

// wireShirt is a shirt as voters see it: what is on it, not who made it.
func wireShirt(s *state, sh shirt) *pb.Shirt {
	out := &pb.Shirt{Id: sh.id, Layout: sh.layout}
	if sh.artID != "" {
		out.Drawing = s.art[sh.artID].drawing
	}
	if sh.sloganID != "" {
		out.Slogan = s.slogans[sh.sloganID].text
	}
	return out
}

func yourShirt(s *state, sh shirt) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_YourShirt{YourShirt: &pb.YourShirt{Shirt: wireShirt(s, sh)}}}
}

// credits is who made a shirt. Only sent once the shirt is out of play, or
// has won its showdown.
func credits(s *state, id string) *pb.Credits {
	sh, ok := s.shirtByID(id)
	if !ok {
		return nil
	}
	c := &pb.Credits{ShirtId: id, DesignerId: sh.designer}
	if sh.artID != "" {
		c.ArtistId = s.art[sh.artID].author
	}
	if sh.sloganID != "" {
		c.WriterId = s.slogans[sh.sloganID].author
	}
	return c
}

// gallery is every shirt in the current showdown, in the order they will come
// on stage. That order is random and public once the showdown starts, so it
// gives nothing away.
func gallery(s *state) *pb.ShirtsServerMessage {
	g := &pb.Gallery{Round: int32(s.round + 1), Final: s.isFinal()}
	for _, id := range s.show.order {
		if sh, ok := s.shirtByID(id); ok {
			g.Shirts = append(g.Shirts, wireShirt(s, sh))
		}
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_Gallery{Gallery: g}}
}

func battlePhase(s *state) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_BattlePhase{BattlePhase: &pb.BattlePhase{
		Battle:       int32(s.show.battle()),
		Battles:      int32(s.show.battles()),
		ChampionId:   s.show.champion,
		Streak:       int32(s.show.streak),
		ChallengerId: s.show.challenger(),
		Rematch:      s.show.rematch,
		Seconds:      seconds(s),
		Final:        s.isFinal(),
	}}}
}

// voteProgress is counts only. Who has voted is nobody's business.
func voteProgress(s *state) *pb.ShirtsServerMessage {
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
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_VoteProgress{VoteProgress: &pb.VoteProgress{
		Voted: int32(voted),
		Total: int32(total),
	}}}
}

func yourVote(shirtID string) *pb.ShirtsServerMessage {
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_YourVote{YourVote: &pb.YourVote{ShirtId: shirtID}}}
}

func battleResult(s *state) *pb.ShirtsServerMessage {
	b := s.last
	br := &pb.BattleResult{
		Battle:          int32(b.number),
		Battles:         int32(s.show.battles()),
		ChampionId:      b.champion,
		ChampionVotes:   int32(b.championVotes),
		ChallengerId:    b.challenger,
		ChallengerVotes: int32(b.challengerVotes),
		WinnerId:        b.out.winner,
		Tied:            b.out.tied,
		KeptOnTie:       b.out.kept,
		Streak:          int32(b.out.streak),
		Seconds:         seconds(s),
	}
	if !b.out.tied {
		br.Loser = credits(s, b.out.loser)
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_BattleResult{BattleResult: br}}
}

func roundWinner(s *state) *pb.ShirtsServerMessage {
	w := s.winners[len(s.winners)-1]
	rw := &pb.RoundWinner{
		Round:   int32(w.round + 1),
		Final:   s.isFinal(),
		ShirtId: w.shirtID,
		Wins:    int32(w.wins),
		Seconds: seconds(s),
	}
	if w.shirtID != "" {
		rw.Credits = credits(s, w.shirtID)
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_RoundWinner{RoundWinner: rw}}
}

// finalResult reveals everything: every shirt and who made it.
func finalResult(s *state) *pb.ShirtsServerMessage {
	fr := &pb.FinalResult{
		ChampionId:   s.champion(),
		BestStreakId: s.bestID,
		BestStreak:   int32(s.best),
		EndedEarly:   s.endedEarly,
	}
	for _, sh := range s.shirts {
		fr.Shirts = append(fr.Shirts, wireShirt(s, sh))
		fr.Credits = append(fr.Credits, credits(s, sh.id))
	}
	for _, w := range s.winners {
		fr.Rounds = append(fr.Rounds, &pb.RoundRecord{Round: int32(w.round + 1), ShirtId: w.shirtID, Wins: int32(w.wins)})
	}
	return &pb.ShirtsServerMessage{Body: &pb.ShirtsServerMessage_FinalResult{FinalResult: fr}}
}
