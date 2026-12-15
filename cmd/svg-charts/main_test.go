package main

import (
	"reflect"
	"testing"
)

func TestWrapText(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		maxChars int
		want     []string
	}{
		{
			name:     "wraps on word boundaries",
			text:     "one two three four five",
			maxChars: 9,
			want:     []string{"one two", "three", "four five"},
		},
		{
			name:     "keeps short text on one line",
			text:     "one two",
			maxChars: 9,
			want:     []string{"one two"},
		},
		{
			name:     "empty text",
			text:     "",
			maxChars: 9,
			want:     []string{""},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := wrapText(tc.text, tc.maxChars); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("wrapText(%q, %d) = %q, want %q", tc.text, tc.maxChars, got, tc.want)
			}
		})
	}
}
