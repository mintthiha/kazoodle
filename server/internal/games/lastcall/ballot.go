package lastcall

import (
	"math/rand/v2"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/lastcall/pb"
)

// ballot is the two challenges decided by a vote: the Worst Sketch, where
// everyone at risk draws the same thing, and the Worst Answer, where they
// write something. The entries go up without names and the one with the most
// votes dies.
type ballot struct {
	drawn bool
}

// Limits on what can be handed in. A drawing is much smaller than Shirt
// Showdown's: one pen, under a minute, and up to twelve of them on every
// screen at once.
const (
	maxQuipLength = 80
	maxStrokes    = 150
	maxPoints     = 2500 // across all strokes; a point is an x,y pair
	canvasSize    = 1000
)

// fits needs two entries to choose between and, with exactly two, someone
// besides their authors to vote: two players each voting for the other is not
// a decision.
func (ballot) fits(risk, others int) bool {
	return risk >= 3 || (risk == 2 && others >= 1)
}

func (b ballot) steps(int) []step {
	create := 40 * time.Second
	if b.drawn {
		create = 50 * time.Second
	}
	return []step{{pb.Step_STEP_PLAY, create}, {pb.Step_STEP_VOTE, 25 * time.Second}}
}

// deal has nothing to do: openFloor chooses the prompt, because it knows which
// ones the match has used.
func (ballot) deal(*floor, *rand.Rand) {}

func (b ballot) play(f *floor, id string, mv *pb.FloorMove, _ time.Time) error {
	if f.at(pb.Step_STEP_VOTE) {
		return castVote(f, id, mv)
	}
	if b.drawn {
		m, ok := mv.GetMove().(*pb.FloorMove_Drawing)
		if !ok {
			return game.Reject(codeBadMove, "this step takes a drawing")
		}
		if err := checkDrawing(m.Drawing); err != nil {
			return err
		}
		f.moves[id] = mv
		return nil
	}
	m, ok := mv.GetMove().(*pb.FloorMove_Text)
	if !ok {
		return game.Reject(codeBadMove, "this step takes an answer")
	}
	answer := game.CleanText(m.Text)
	if answer == "" {
		return game.Reject(codeTextEmpty, "the answer is empty")
	}
	if utf8.RuneCountInString(answer) > maxQuipLength {
		return game.Reject(codeTextTooLong, "the answer is over %d characters", maxQuipLength)
	}
	f.moves[id] = &pb.FloorMove{Move: &pb.FloorMove_Text{Text: answer}}
	return nil
}

func castVote(f *floor, id string, mv *pb.FloorMove) error {
	m, ok := mv.GetMove().(*pb.FloorMove_Vote)
	if !ok {
		return game.Reject(codeBadMove, "this step takes a vote")
	}
	i := slices.IndexFunc(f.ballot, func(e entry) bool { return e.id == m.Vote })
	if i < 0 {
		return game.Reject(codeBadMove, "there is no entry %q", m.Vote)
	}
	if f.ballot[i].author == id {
		return game.Reject(codeOwnEntry, "%s made entry %s", id, m.Vote)
	}
	f.votes[id] = m.Vote
	return nil
}

// checkDrawing returns a *game.Rejected if d cannot be handed in.
func checkDrawing(d *pb.Drawing) error {
	if len(d.GetStrokes()) == 0 {
		return game.Reject(codeDrawingEmpty, "the drawing is empty")
	}
	if len(d.GetStrokes()) > maxStrokes {
		return game.Reject(codeDrawingTooBig, "%d strokes, over %d", len(d.GetStrokes()), maxStrokes)
	}
	points := 0
	for i, s := range d.GetStrokes() {
		pts := s.GetPoints()
		if len(pts) == 0 || len(pts)%2 != 0 {
			return game.Reject(codeBadMove, "stroke %d has %d coordinates", i, len(pts))
		}
		points += len(pts) / 2
		if points > maxPoints {
			return game.Reject(codeDrawingTooBig, "over %d points", maxPoints)
		}
		for _, v := range pts {
			if v < 0 || v > canvasSize {
				return game.Reject(codeBadMove, "stroke %d has a point off the paper: %d", i, v)
			}
		}
	}
	return nil
}

// openBallot puts every entry handed in by someone still here up for the vote,
// in a random order, so neither the order nor the letter says whose it is.
func (f *floor) openBallot(r *rand.Rand) {
	var up []entry // a fresh slice: an older state may still hold the last one
	for _, id := range f.risk {
		if _, ok := f.moves[id]; ok {
			up = append(up, entry{author: id})
		}
	}
	r.Shuffle(len(up), func(i, j int) { up[i], up[j] = up[j], up[i] })
	for i := range up {
		up[i].id = string(rune('A' + i))
	}
	f.ballot = up
}

// wireEntry is an entry as everyone sees it: what was made, never by whom.
func (f *floor) wireEntry(e entry) *pb.Entry {
	mv := f.moves[e.author]
	return &pb.Entry{Id: e.id, Text: mv.GetText(), Drawing: mv.GetDrawing()}
}

// resolve: whoever handed nothing in dies. Of the rest, the entry with the
// most votes dies, ties included. If there was a vote and nobody used it, the
// house picks one; with a single entry there was nothing to vote on, and it
// is safe.
func (ballot) resolve(f *floor, r *rand.Rand) outcome {
	author := make(map[string]string) // entry id -> who made it
	var standing []string             // authors on the ballot and still here
	for _, e := range f.ballot {
		author[e.id] = e.author
		if slices.Contains(f.risk, e.author) {
			standing = append(standing, e.author)
		}
	}
	against := make(map[string]int) // author -> votes
	most := 0
	for _, id := range f.votes {
		a := author[id]
		against[a]++
		most = max(most, against[a])
	}

	var out outcome
	chosen := ""
	if most == 0 && len(f.ballot) >= 2 && len(standing) > 0 {
		chosen = standing[r.IntN(len(standing))]
		out.houseChose = true
	}
	out.results = f.byPlayer(func(id string, res *pb.FloorReveal_Result) {
		if res.Missed {
			res.Died = true
			return
		}
		res.Score = int32(against[id])
		res.Died = id == chosen || (most > 0 && against[id] == most)
		for _, e := range f.ballot {
			if e.author == id {
				res.Entry = f.wireEntry(e)
			}
		}
	})
	return out
}
