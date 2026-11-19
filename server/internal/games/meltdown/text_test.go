package meltdown

import (
	"strings"
	"testing"
)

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
