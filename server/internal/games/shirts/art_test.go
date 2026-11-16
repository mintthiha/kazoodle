package shirts

import (
	"errors"
	"strings"
	"testing"

	"github.com/mintthiha/party-games/server/internal/game"
	"github.com/mintthiha/party-games/server/internal/games/shirts/pb"
)

// line is one ink stroke through these points.
func line(points ...int32) *pb.Stroke {
	return &pb.Stroke{Color: inkColors[0], Width: brushWidths[1], Points: points}
}

func drawingOf(strokes ...*pb.Stroke) *pb.Drawing {
	return &pb.Drawing{Strokes: strokes}
}

// rejectCode is the code of a *game.Rejected, or "" for nil and "not rejected"
// for any other error.
func rejectCode(err error) string {
	if err == nil {
		return ""
	}
	var r *game.Rejected
	if errors.As(err, &r) {
		return r.Code
	}
	return "not rejected: " + err.Error()
}

func TestCheckDrawing(t *testing.T) {
	many := func(n int) []*pb.Stroke {
		out := make([]*pb.Stroke, n)
		for i := range out {
			out[i] = line(1, 1)
		}
		return out
	}
	long := make([]int32, 0, 2*(maxPoints+1))
	for i := 0; i <= maxPoints; i++ {
		long = append(long, int32(i%1000), 5)
	}
	eraser := &pb.Stroke{Erase: true, Width: brushWidths[0], Points: []int32{1, 1}}

	tests := []struct {
		name string
		d    *pb.Drawing
		want string
	}{
		{"a line", drawingOf(line(0, 0, 1000, 1000)), ""},
		{"a dot", drawingOf(line(500, 500)), ""},
		{"ink then the eraser", drawingOf(line(1, 1, 2, 2), eraser), ""},
		{"the eraser's colour is ignored", drawingOf(line(1, 1), &pb.Stroke{Erase: true, Color: "nope", Width: 6, Points: []int32{1, 1}}), ""},
		{"nothing", drawingOf(), codeDrawingEmpty},
		{"nil", nil, codeDrawingEmpty},
		{"only the eraser", drawingOf(eraser), codeDrawingEmpty},
		{"a stroke with no points", drawingOf(line()), codeDrawingBad},
		{"half a point", drawingOf(line(1, 2, 3)), codeDrawingBad},
		{"off the canvas", drawingOf(line(1001, 5)), codeDrawingBad},
		{"negative", drawingOf(line(-1, 5)), codeDrawingBad},
		{"a colour off the palette", drawingOf(&pb.Stroke{Color: "#123456", Width: 6, Points: []int32{1, 1}}), codeDrawingBad},
		{"a brush size off the list", drawingOf(&pb.Stroke{Color: inkColors[0], Width: 7, Points: []int32{1, 1}}), codeDrawingBad},
		{"as many strokes as allowed", drawingOf(many(maxStrokes)...), ""},
		{"too many strokes", drawingOf(many(maxStrokes + 1)...), codeDrawingTooBig},
		{"too many points", drawingOf(line(long...)), codeDrawingTooBig},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rejectCode(checkDrawing(tt.d)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckLayout(t *testing.T) {
	tests := []struct {
		name string
		in   *pb.Layout
		want string
	}{
		{"missing means defaults", nil, ""},
		{"empty means defaults", &pb.Layout{}, ""},
		{"a full layout", &pb.Layout{ShirtColor: shirtColors[3], TextColor: inkColors[1], ArtX: 0, ArtY: 1000, ArtSize: 1000, Text: pb.TextPlacement_TEXT_PLACEMENT_TOP}, ""},
		{"a shirt colour off the palette", &pb.Layout{ShirtColor: "#000000"}, codeLayoutBad},
		{"a text colour off the palette", &pb.Layout{TextColor: "red"}, codeLayoutBad},
		{"off the print area", &pb.Layout{ArtX: 1001}, codeLayoutBad},
		{"too small", &pb.Layout{ArtSize: minArtSize - 1}, codeLayoutBad},
		{"too big", &pb.Layout{ArtSize: maxArtSize + 1}, codeLayoutBad},
		{"a placement that does not exist", &pb.Layout{Text: 9}, codeLayoutBad},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := checkLayout(tt.in)
			if got := rejectCode(err); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			if err != nil {
				return
			}
			if out.GetShirtColor() == "" || out.GetTextColor() == "" || out.GetArtSize() == 0 ||
				out.GetText() == pb.TextPlacement_TEXT_PLACEMENT_UNSPECIFIED {
				t.Errorf("defaults not filled in: %v", out)
			}
		})
	}
}

func TestCheckLayoutLeavesItsInputAlone(t *testing.T) {
	in := &pb.Layout{}
	if _, err := checkLayout(in); err != nil {
		t.Fatal(err)
	}
	if in.GetShirtColor() != "" || in.GetArtSize() != 0 {
		t.Errorf("checkLayout filled in the caller's message: %v", in)
	}
}

func TestCleanAndCheckSlogan(t *testing.T) {
	tests := []struct {
		name, in, clean, code string
	}{
		{"plain", "I paused my game to be here", "I paused my game to be here", ""},
		{"whitespace folds", "  too \n\t many   spaces ", "too many spaces", ""},
		{"control characters go", "bell\x07 ring", "bell ring", ""},
		{"empty", "   ", "", codeSloganEmpty},
		{"exactly the limit", strings.Repeat("é", maxSloganLength), strings.Repeat("é", maxSloganLength), ""},
		{"one over", strings.Repeat("a", maxSloganLength+1), strings.Repeat("a", maxSloganLength+1), codeSloganTooLong},
		{"markup is kept as text", "<b>hi</b>", "<b>hi</b>", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanSlogan(tt.in)
			if got != tt.clean {
				t.Errorf("cleanSlogan = %q, want %q", got, tt.clean)
			}
			if code := rejectCode(checkSlogan(got)); code != tt.code {
				t.Errorf("checkSlogan = %q, want %q", code, tt.code)
			}
		})
	}
}
