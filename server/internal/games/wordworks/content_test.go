package wordworks

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func TestTheShippedContentLoads(t *testing.T) {
	if _, err := load(contentJSON); err != nil {
		t.Fatal(err)
	}
}

func TestBrokenContentIsCaught(t *testing.T) {
	tests := []struct {
		name, json, want string
	}{
		{"not json", `{`, "parsing"},
		{"missing prompts", `{"prompts": {}}`, "family-friendly prompts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load([]byte(tt.json))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error about %q", err, tt.want)
			}
		})
	}
}

func TestPickPromptsAvoidsRepeatsAndEdgyOnes(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	safe := 0
	for _, p := range content.Prompts[catOffice] {
		if !p.Edgy {
			safe++
		}
	}
	// Take every family-safe office prompt one at a time: each must be new.
	asked := make(map[string]bool)
	for range safe {
		id := pickPrompts(catOffice, 1, true, asked, rng)[0]
		p, ok := promptByID(id)
		if !ok || p.Edgy {
			t.Fatalf("picked %q (edgy %v, found %v)", id, p.Edgy, ok)
		}
		if asked[id] {
			t.Fatalf("%s came back while fresh prompts were left", id)
		}
		asked[id] = true
	}
	// With every one asked, it still deals: repeats rather than nothing.
	if got := pickPrompts(catOffice, 3, true, asked, rng); len(got) != 3 {
		t.Errorf("got %v once the bank ran out", got)
	}
}

func TestPromptByIDRejectsNonsense(t *testing.T) {
	for _, id := range []string{"", "warmup", "warmup/x", "warmup/-1", "nope/0", "warmup/9999"} {
		if _, ok := promptByID(id); ok {
			t.Errorf("%q found a prompt", id)
		}
	}
}
