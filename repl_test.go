package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input string
		want []string
	}{
		"empty string": {input: "", want: []string{}},
		"one word lowercase": {input: "hello", want: []string{"hello"}},
		"one word uppercase": {input: "HELLO", want: []string{"hello"}},
		"one word camelcase": {input: "hElLo", want: []string{"hello"}},
		"multiple words lowercase": {input: "hello world", want: []string{"hello", "world"}},
		"multiple words with uppercase": {input: "Charmander Bulbasaur PIKACHU", want: []string{"charmander", "bulbasaur", "pikachu"}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("%s: Lengths don't match. Expected: %v, got: %v", name, len(tc.want), len(got))
			}
			if !reflect.DeepEqual(tc.want, got) {
				t.Fatalf("%s: expected: %v, got : %v", name, tc.want, got)
			}
		})
	}
}