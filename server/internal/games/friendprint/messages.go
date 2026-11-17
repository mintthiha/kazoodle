package friendprint

import (
	"maps"
	"slices"

	"github.com/mintthiha/party-games/server/internal/games/friendprint/pb"
)

// The builders below turn state into wire messages. Two rules hold for all of
// them, and they are why each one only reads the fields it does:
//
//   - A broadcast never carries a ballot, or anything a ballot could be read
//     from, before the role it is about is revealed. Even then it carries
//     counts and who scored, not who put whom where.
//   - A private message only tells a player about their own votes, ballot
//     and defence.

func seconds(s *state) int32 {
	return int32(s.shown().Seconds())
}

func wireTheme(t theme, locale string) *pb.Theme {
	l := t.in(locale)
	return &pb.Theme{Id: t.ID, Name: l.Name, Description: l.Description}
}

func wireTallies(rows []tallyRow) []*pb.Tally {
	out := make([]*pb.Tally, 0, len(rows))
	for _, r := range rows {
		out = append(out, &pb.Tally{PlayerId: r.id, Votes: int32(r.votes)})
	}
	return out
}

func wireStanding(row standing) *pb.Standing {
	return &pb.Standing{
		PlayerId: row.id,
		Score:    int32(row.score),
		Delta:    int32(row.delta),
		Rank:     int32(row.rank),
	}
}

func themeVotePhase(s *state) *pb.FriendprintServerMessage {
	tv := &pb.ThemeVotePhase{
		Round:     int32(s.round + 1),
		Rounds:    int32(s.opts.rounds),
		Seconds:   seconds(s),
		PlayerIds: slices.Clone(s.cast),
	}
	for _, id := range s.offers {
		if t, ok := themeByID(id); ok {
			tv.Themes = append(tv.Themes, wireTheme(t, s.locale))
		}
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_ThemeVotePhase{ThemeVotePhase: tv}}
}

func yourThemeVote(themeID string) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_YourThemeVote{YourThemeVote: &pb.YourThemeVote{ThemeId: themeID}}}
}

// progress is who the current phase waits on and whether each is done: done
// or not, never what. Join order, so it reads the same on every screen.
func progress(s *state) *pb.FriendprintServerMessage {
	waited := s.waitedOn()
	out := make([]*pb.PlayerProgress, 0, len(waited))
	for _, id := range waited {
		out = append(out, &pb.PlayerProgress{PlayerId: id, Done: s.doneWith(id)})
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_Progress{Progress: &pb.Progress{Players: out}}}
}

func rolesPhase(s *state) *pb.FriendprintServerMessage {
	th, _ := themeByID(s.theme) // set by chooseTheme, from the catalogue
	rp := &pb.RolesPhase{
		Round:      int32(s.round + 1),
		Seconds:    seconds(s),
		Theme:      wireTheme(th, s.locale),
		Drawn:      s.themeDrawn,
		ThemeVotes: make([]int32, len(s.themeCounts)),
	}
	for i, n := range s.themeCounts {
		rp.ThemeVotes[i] = int32(n)
	}
	for _, id := range s.roles {
		if r, ok := th.roleByID(id); ok {
			w := r.in(s.locale)
			rp.Roles = append(rp.Roles, &pb.Role{Id: r.ID, Name: w.Name, Description: w.Description})
		}
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_RolesPhase{RolesPhase: rp}}
}

func assignPhase(s *state) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_AssignPhase{AssignPhase: &pb.AssignPhase{
		Round:   int32(s.round + 1),
		Seconds: seconds(s),
	}}}
}

// yourBallot is a player's own ballot as the server holds it.
func yourBallot(s *state, playerID string) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_YourBallot{YourBallot: &pb.YourBallot{
		// A copy: the message is marshalled later, on the room's goroutine,
		// and must not share a map with the state.
		Assignments: maps.Clone(s.ballots[playerID]),
		Locked:      s.locked[playerID],
	}}}
}

// roleReveal is the count for the role being revealed: how many ballots gave
// it to whom, and the winner if there is a single leader.
func roleReveal(s *state) *pb.FriendprintServerMessage {
	r := s.results[s.cursor]
	rr := &pb.RoleReveal{
		Round:     int32(s.round + 1),
		Seconds:   seconds(s),
		Index:     int32(s.cursor + 1),
		Total:     int32(len(s.results)),
		RoleId:    r.role,
		Tallies:   wireTallies(sortedTally(r.counts, s.cast)),
		WinnerId:  r.winner,
		ScorerIds: slices.Clone(r.scorers),
	}
	if r.isTie() {
		rr.TiedIds = slices.Clone(r.leaders)
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_RoleReveal{RoleReveal: rr}}
}

func defencePhase(s *state) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_DefencePhase{DefencePhase: &pb.DefencePhase{
		Seconds:      seconds(s),
		RoleId:       s.results[s.cursor].role,
		CandidateIds: slices.Clone(s.tie.candidates),
		SuddenDeath:  s.tie.sudden,
		MaxLength:    maxDefenceLength,
	}}}
}

func yourDefence(word string) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_YourDefence{YourDefence: &pb.YourDefence{Word: word}}}
}

// tieVotePhase shows every tied player's word. A player who wrote nothing is
// still listed, with an empty word: they are still in the running.
func tieVotePhase(s *state) *pb.FriendprintServerMessage {
	tv := &pb.TieVotePhase{
		Seconds:     seconds(s),
		RoleId:      s.results[s.cursor].role,
		VoterIds:    slices.Clone(s.tie.voters),
		SuddenDeath: s.tie.sudden,
	}
	for _, id := range s.tie.candidates {
		tv.Defences = append(tv.Defences, &pb.Defence{PlayerId: id, Word: s.tie.words[id]})
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_TieVotePhase{TieVotePhase: tv}}
}

func yourTieVote(target string) *pb.FriendprintServerMessage {
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_YourTieVote{YourTieVote: &pb.YourTieVote{PlayerId: target}}}
}

func tieResult(s *state) *pb.FriendprintServerMessage {
	r := s.results[s.cursor]
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_TieResult{TieResult: &pb.TieResult{
		Seconds:   seconds(s),
		RoleId:    r.role,
		WinnerId:  r.winner,
		Outcome:   r.outcome,
		Tallies:   wireTallies(sortedTally(r.tieCounts, s.cast)),
		Bonus:     int32(r.bonus),
		ScorerIds: slices.Clone(r.scorers),
	}}}
}

func roundRecap(s *state) *pb.FriendprintServerMessage {
	rc := &pb.RoundRecap{Round: int32(s.round + 1), Seconds: seconds(s)}
	for _, r := range s.results {
		rc.Results = append(rc.Results, &pb.RoleResult{
			RoleId:   r.role,
			WinnerId: r.winner,
			Votes:    int32(r.counts[r.winner]),
			TieBreak: r.tieBreak,
		})
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_RoundRecap{RoundRecap: rc}}
}

func leaderboard(s *state) *pb.FriendprintServerMessage {
	lb := &pb.Leaderboard{
		Round:   int32(s.round + 1),
		Rounds:  int32(s.opts.rounds),
		Seconds: seconds(s),
	}
	for _, row := range rankPlayers(s.present, s.banked, s.points) {
		lb.Standings = append(lb.Standings, wireStanding(row))
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_Leaderboard{Leaderboard: lb}}
}

// finalResult reveals the match: the standings, the winners, and a title for
// every player still here.
func finalResult(s *state) *pb.FriendprintServerMessage {
	rows := rankPlayers(s.present, s.banked, s.points)
	fr := &pb.FinalResult{WinnerIds: winners(rows), EndedEarly: s.endedEarly}

	// The stand-in titles are dealt in a shuffled order by seat, so two
	// players with no roles never get the same one.
	fallbacks := s.rng(rngFallback).Perm(len(content.FallbackTitles))

	for _, row := range rows {
		fr.Standings = append(fr.Standings, wireStanding(row))
		fr.Titles = append(fr.Titles, s.titleOf(row.id, fallbacks))
	}
	return &pb.FriendprintServerMessage{Body: &pb.FriendprintServerMessage_FinalResult{FinalResult: fr}}
}

// titleOf builds one player's title from the roles they earned, or deals
// them a stand-in if they earned none.
func (s *state) titleOf(playerID string, fallbacks []int) *pb.Title {
	out := &pb.Title{PlayerId: playerID}
	var earned []words
	for _, e := range s.earned {
		if e.player != playerID {
			continue
		}
		th, _ := themeByID(e.theme) // both ids were recorded from the
		r, _ := th.roleByID(e.role) // catalogue when the role was given
		w := r.in(s.locale)
		earned = append(earned, w)
		out.Roles = append(out.Roles, &pb.EarnedRole{
			Round: int32(e.round + 1),
			Theme: th.in(s.locale).Name,
			Name:  w.Name,
		})
	}
	if len(earned) == 0 {
		seat := max(slices.Index(s.roster, playerID), 0)
		out.Title = content.FallbackTitles[fallbacks[seat%len(fallbacks)]].in(s.locale)
		out.Fallback = true
		return out
	}
	out.Title = titleFor(earned, s.locale)
	return out
}
