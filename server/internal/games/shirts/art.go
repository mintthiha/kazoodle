package shirts

import (
	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

// The fixed palettes and brush sizes. They are fixed, rather than any colour a
// phone sends, so every shirt is printable on every screen and a client cannot
// send a "colour" that is really a long string.
//
// The web client has the same lists (web/src/games/shirts/palette.ts). A
// colour or size missing there is merely not offered; one missing here is
// refused, so this side is the one that decides.
var (
	inkColors = []string{
		"#111111", "#ffffff", "#e53935", "#fb8c00", "#fdd835",
		"#43a047", "#1e88e5", "#8e24aa", "#ec407a", "#6d4c41",
	}
	shirtColors = []string{
		"#f5f5f5", "#1a1a1a", "#9e9e9e", "#c62828", "#1a237e",
		"#2e7d32", "#f9a825", "#f48fb1", "#4fc3f7", "#ef6c00",
	}
	brushWidths = []int32{6, 14, 28, 56}
)

// Size limits on a drawing. A finger drawing for a minute on a phone, after the
// client drops points closer together than a few units, comes to a couple of
// thousand points. The limits leave room for that and stop a client from
// sending a megabyte that every phone in the room then has to draw.
const (
	canvasSize   = 1000 // points are in 0..canvasSize on both axes
	maxStrokes   = 400
	maxPoints    = 8000 // across all strokes; a point is an x,y pair
	minArtSize   = 250
	maxArtSize   = 1000
	defaultArtSz = 700
)

// checkDrawing returns a *game.Rejected if d cannot be handed in: empty, too
// big, or holding a colour, size or point the game does not draw.
func checkDrawing(d *pb.Drawing) error {
	strokes := d.GetStrokes()
	if len(strokes) > maxStrokes {
		return game.Reject(codeDrawingTooBig, "%d strokes, over %d", len(strokes), maxStrokes)
	}
	points := 0
	inked := false
	for i, s := range strokes {
		pts := s.GetPoints()
		if len(pts) == 0 || len(pts)%2 != 0 {
			return game.Reject(codeDrawingBad, "stroke %d has %d coordinates", i, len(pts))
		}
		points += len(pts) / 2
		if points > maxPoints {
			return game.Reject(codeDrawingTooBig, "over %d points", maxPoints)
		}
		for _, v := range pts {
			if v < 0 || v > canvasSize {
				return game.Reject(codeDrawingBad, "stroke %d has a point off the canvas: %d", i, v)
			}
		}
		if !contains(brushWidths, s.GetWidth()) {
			return game.Reject(codeDrawingBad, "stroke %d has width %d", i, s.GetWidth())
		}
		if s.GetErase() {
			continue
		}
		if !contains(inkColors, s.GetColor()) {
			return game.Reject(codeDrawingBad, "stroke %d has colour %q", i, s.GetColor())
		}
		inked = true
	}
	if !inked {
		// No strokes at all, or only the eraser: nothing would show on a
		// shirt.
		return game.Reject(codeDrawingEmpty, "the drawing is empty")
	}
	return nil
}

// checkLayout returns l with its defaults filled in, or a *game.Rejected if
// any part of it is out of range. It never changes l itself, which belongs to
// the caller's message.
func checkLayout(l *pb.Layout) (*pb.Layout, error) {
	if l == nil {
		l = &pb.Layout{}
	}
	out := &pb.Layout{
		ShirtColor: l.GetShirtColor(),
		ArtX:       l.GetArtX(),
		ArtY:       l.GetArtY(),
		ArtSize:    l.GetArtSize(),
		Text:       l.GetText(),
		TextColor:  l.GetTextColor(),
	}
	if out.ShirtColor == "" {
		out.ShirtColor = shirtColors[0]
	}
	if out.TextColor == "" {
		out.TextColor = inkColors[0]
	}
	if out.ArtSize == 0 {
		out.ArtSize = defaultArtSz
	}
	if out.Text == pb.TextPlacement_TEXT_PLACEMENT_UNSPECIFIED {
		out.Text = pb.TextPlacement_TEXT_PLACEMENT_BOTTOM
	}

	switch {
	case !contains(shirtColors, out.ShirtColor):
		return nil, game.Reject(codeLayoutBad, "shirt colour %q", out.ShirtColor)
	case !contains(inkColors, out.TextColor):
		return nil, game.Reject(codeLayoutBad, "text colour %q", out.TextColor)
	case out.ArtX < 0 || out.ArtX > canvasSize || out.ArtY < 0 || out.ArtY > canvasSize:
		return nil, game.Reject(codeLayoutBad, "drawing at %d,%d", out.ArtX, out.ArtY)
	case out.ArtSize < minArtSize || out.ArtSize > maxArtSize:
		return nil, game.Reject(codeLayoutBad, "drawing size %d", out.ArtSize)
	case out.Text < pb.TextPlacement_TEXT_PLACEMENT_TOP || out.Text > pb.TextPlacement_TEXT_PLACEMENT_BOTTOM:
		return nil, game.Reject(codeLayoutBad, "text placement %d", out.Text)
	}
	return out, nil
}

// defaultLayout is the shirt the server puts together for a player whose
// design never arrived: white, the drawing in the middle, the slogan under it.
func defaultLayout() *pb.Layout {
	return &pb.Layout{
		ShirtColor: shirtColors[0],
		ArtX:       canvasSize / 2,
		ArtY:       420,
		ArtSize:    defaultArtSz,
		Text:       pb.TextPlacement_TEXT_PLACEMENT_BOTTOM,
		TextColor:  inkColors[0],
	}
}

// contains reports whether v is in xs. The [T comparable] makes it generic: it
// works for the string palettes and the int32 sizes alike, as long as values
// of T can be compared with ==. TypeScript's equivalent is a function with a
// type parameter, <T>(xs: T[], v: T) => boolean.
func contains[T comparable](xs []T, v T) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
