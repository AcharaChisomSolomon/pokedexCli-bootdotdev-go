package main

import (
	"testing"
	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	cases := map[string]struct{
		input string
		want  []string
	}{
		"whitespace before text": {
			input: "  hello  world", 
			want: []string{"hello", "world"},
		},
		"whitespace after text": {
			input: "hello  world  ",
			want: []string{"hello", "world"},
		},
		"consecutive whitespace within text": {
			input: "hello   world",
			want: []string{"hello", "world"},
		},
		"whitespace before, whithin and after text": {
			input: "   hello    world     ",
			want: []string{"hello", "world"},
		},
		"words with uppercase": {
			input: "   HEllO   WorlD   ",
			want: []string{"hello", "world"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(tc.input)
			diff := cmp.Diff(tc.want, got)
			if diff != "" {
				t.Fatalf("%s", diff)
			}
		})
	}
}