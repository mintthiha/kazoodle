package lastcall

import (
	"slices"
	"strings"
	"testing"
)

// TestContentIsThere: load already refuses anything malformed when the program
// starts, so these are about there being enough of it.
func TestContentIsThere(t *testing.T) {
	perCategory := map[string]int{}
	perDifficulty := map[int]int{}
	for _, q := range content.questions {
		perCategory[q.Category]++
		perDifficulty[q.Difficulty]++
		if n := len([]rune(q.Prompt.en)); n > 140 {
			t.Errorf("%s: %d characters is too long to read in time", q.ID, n)
		}
	}
	t.Logf("%d questions: %v, by difficulty %v", len(content.questions), perCategory, perDifficulty)
	for c := range content.categories {
		if perCategory[c] < 5 {
			t.Errorf("category %s has %d questions", c, perCategory[c])
		}
	}
	for d := 1; d <= 3; d++ {
		if perDifficulty[d] < 20 {
			t.Errorf("difficulty %d has %d questions", d, perDifficulty[d])
		}
	}
	for _, e := range content.escape {
		for _, l := range locales {
			for _, in := range e.In {
				if slices.ContainsFunc(e.Out, func(o text) bool { return o.in(l) == in.in(l) }) {
					t.Errorf("escape %s: %q both belongs and does not", e.ID, in.in(l))
				}
			}
		}
	}
}

// TestQuestionsDoNotRepeat plays more rounds than any match has.
func TestQuestionsDoNotRepeat(t *testing.T) {
	asked, used := map[string]bool{}, []string{}
	r := testRand()
	for round := 1; round <= 15; round++ {
		q := pickQuestion(round, asked, used, r)
		if asked[q.ID] {
			t.Fatalf("round %d asks %s again", round, q.ID)
		}
		if q.Difficulty != difficultyFor(round) {
			t.Errorf("round %d: difficulty %d", round, q.Difficulty)
		}
		if len(used) > 0 && used[len(used)-1] == q.Category {
			t.Errorf("round %d: %s twice running", round, q.Category)
		}
		asked[q.ID] = true
		used = append(used, q.Category)
	}
}

func TestLoadRefusesBrokenContent(t *testing.T) {
	ok := func(b []byte) []byte { return b }
	tests := []struct {
		name  string
		spoil func([]byte) []byte
		want  string
	}{
		{"not JSON", func([]byte) []byte { return []byte("{") }, "trivia.json"},
		{"a category nobody listed", func([]byte) []byte {
			return []byte(`{"categories":{},"questions":[{"id":"a","c":"zoo","d":1,"q":"?","a":["1","2","3","4"],"x":"x"}]}`)
		}, "no category"},
		{"three answers", func([]byte) []byte {
			return []byte(`{"categories":{"zoo":"Zoo"},"questions":[{"id":"a","c":"zoo","d":1,"q":"?","a":["1","2","3"],"x":"x"}]}`)
		}, "3 answers"},
		{"the same answer twice", func([]byte) []byte {
			return []byte(`{"categories":{"zoo":"Zoo"},"questions":[{"id":"a","c":"zoo","d":1,"q":"?","a":["1","1","3","4"],"x":"x"}]}`)
		}, "twice"},
		{"fine", ok, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load(tt.spoil(triviaJSON), escapeJSON, promptsJSON, linesJSON)
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want something about %q", err, tt.want)
			}
		})
	}
}

func TestDictionaries(t *testing.T) {
	for l, d := range dictionaries {
		if len(d) < 50_000 || !slices.IsSorted(d) {
			t.Errorf("%s: %d words, sorted %v", l, len(d), slices.IsSorted(d))
		}
	}
	tests := []struct {
		locale, word string
		want         bool
	}{
		{"en", "Stone", true}, {"en", "stoen", false}, {"en", "", false},
		{"fr", "élève", true}, {"fr", " CŒUR ", true}, {"fr", "zzz", false},
	}
	for _, tt := range tests {
		if got := dictionaryFor(tt.locale).has(normalise(tt.word)); got != tt.want {
			t.Errorf("%s %q: %v", tt.locale, tt.word, got)
		}
	}
	r := testRand()
	for l, d := range dictionaries {
		for range 50 {
			pool := dealLetters(d, r)
			if len(pool) != poolLetters || len(d.longest(pool)) < goodWord {
				t.Errorf("%s: a poor pool %v", l, pool)
			}
		}
	}
}
