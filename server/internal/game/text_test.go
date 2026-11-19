package game

import "testing"

func TestCleanText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{name: "plain", in: "I love naps", want: "I love naps"},
		{name: "ends trimmed", in: "  hello  ", want: "hello"},
		{name: "newlines folded", in: "one\n\ntwo\tthree", want: "one two three"},
		{name: "control characters dropped", in: "bell\x07 ring", want: "bell ring"},
		{name: "accents and emoji kept", in: "crème brûlée 🍮", want: "crème brûlée 🍮"},
		{name: "only spaces", in: " \n ", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CleanText(tt.in); got != tt.want {
				t.Errorf("CleanText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
