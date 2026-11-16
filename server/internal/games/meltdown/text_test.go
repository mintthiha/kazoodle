package meltdown

import (
	"strings"
	"testing"
)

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
			if got := cleanText(tt.in); got != tt.want {
				t.Errorf("cleanText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCheckText(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string // rejection code, "" for accepted
	}{
		{name: "empty", text: "", want: codeTextEmpty},
		{name: "at the limit", text: strings.Repeat("a", 10), want: ""},
		{name: "over the limit", text: strings.Repeat("a", 11), want: codeTextTooLong},
		// Ten characters, twenty bytes: counted the way a browser does.
		{name: "accents count once", text: strings.Repeat("é", 10), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rejectCode(checkText(tt.text, 10)); got != tt.want {
				t.Errorf("checkText = %q, want %q", got, tt.want)
			}
		})
	}
}
