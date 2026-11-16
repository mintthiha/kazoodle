package game

import "testing"

func TestMatchLocale(t *testing.T) {
	tests := []struct {
		name    string
		locales []string
		want    string
	}{
		{name: "most players read French", locales: []string{"en", "fr", "fr-CA"}, want: "fr"},
		{name: "a tie goes to the first to join", locales: []string{"fr", "en", "en", "fr"}, want: "fr"},
		{name: "an unknown language reads the fallback", locales: []string{"de", "de", "fr"}, want: "en"},
		{name: "case does not matter", locales: []string{"FR-fr"}, want: "fr"},
		{name: "one player", locales: []string{"en-GB"}, want: "en"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := make([]Player, len(tt.locales))
			for i, loc := range tt.locales {
				ps[i] = Player{ID: string(rune('a' + i)), Locale: loc}
			}
			if got := MatchLocale(ps, []string{"en", "fr"}); got != tt.want {
				t.Errorf("MatchLocale = %q, want %q", got, tt.want)
			}
		})
	}
}
