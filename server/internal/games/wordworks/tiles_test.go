package wordworks

import (
	"slices"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"plain words", "eggs and toast", []string{"eggs", "and", "toast"}},
		{"edge punctuation goes", "dogs, cats; (birds)!", []string{"dogs", "cats", "birds"}},
		{"inner punctuation stays", "don't be self-made", []string{"don't", "be", "self-made"}},
		{"curly apostrophe stays", "it’s fine", []string{"it’s", "fine"}},
		{"symbols and emoji stay", "costs $5 🍕", []string{"costs", "$5", "🍕"}},
		{"punctuation alone is no word", "well ... ok —", []string{"well", "ok"}},
		{"a sentence start loses its capital", "My cat. Her dog", []string{"my", "cat", "her", "dog"}},
		{"a quoted sentence end counts", `"Hi!" Then bye`, []string{"hi", "then", "bye"}},
		{"I keeps its capital", "I think I'm right", []string{"I", "think", "I'm", "right"}},
		{"acronyms keep theirs", "NASA called", []string{"NASA", "called"}},
		{"mid-sentence capitals stay", "visit Paris now", []string{"visit", "Paris", "now"}},
		{"French starts lose theirs too", "Le chat dort", []string{"le", "chat", "dort"}},
		{"a word past the limit is dropped", "short aaaaaaaaaaaaaaaaaaaaaaaaa end", []string{"short", "end"}},
		{"nothing at all", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tokenize(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("tokenize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCountWordsMatchesTheTiles(t *testing.T) {
	if n := countWords("one, two... three!! ?"); n != 3 {
		t.Errorf("counted %d words, want 3", n)
	}
}

func TestJoinTiles(t *testing.T) {
	tests := []struct {
		name   string
		tiles  []string
		locale string
		want   string
	}{
		{"spaces between words, capital first", []string{"my", "cat", "is", "a", "boss"}, "en", "My cat is a boss"},
		{"punctuation attaches", []string{"why", "not", "?", "really", "!"}, "en", "Why not? really!"},
		{"a leading capital is kept", []string{"I", "nap"}, "en", "I nap"},
		{"French takes a thin space before ? and !", []string{"pourquoi", "pas", "?"}, "fr", "Pourquoi pas ?"},
		{"French full stops attach", []string{"oui", "."}, "fr", "Oui."},
		{"emoji first", []string{"🍕", "forever"}, "en", "🍕 forever"},
		{"empty", nil, "en", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := joinTiles(tt.tiles, tt.locale); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsBlockedIgnoresCase(t *testing.T) {
	tests := []struct {
		word, locale string
		want         bool
	}{
		{"Shit", "en", true},
		{"merde", "fr", true},
		{"merde", "en", false}, // each language has its own list
		{"sandwich", "en", false},
	}
	for _, tt := range tests {
		if got := isBlocked(tt.word, tt.locale); got != tt.want {
			t.Errorf("isBlocked(%q, %s) = %v, want %v", tt.word, tt.locale, got, tt.want)
		}
	}
}
