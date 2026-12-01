package wordcount

import (
	"maps"
	"slices"
	"testing"
)

func TestTokens(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{name: "empty", in: "", want: nil},
		{name: "only punctuation", in: " ,.!?- ", want: nil},
		{name: "punctuation", in: "Hello, world!", want: []string{"hello", "world"}},
		{name: "apostrophe and hyphen split", in: "don't re-run", want: []string{"don", "t", "re", "run"}},
		{name: "underscore and newline split", in: "a_b\nc\td", want: []string{"a", "b", "c", "d"}},
		{name: "digits", in: "go1 22 times", want: []string{"go1", "22", "times"}},
		{name: "unicode", in: "Привет, МИР!", want: []string{"привет", "мир"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokens(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("Tokens(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want map[string]int
	}{
		{name: "nil", in: nil, want: map[string]int{}},
		{name: "empty", in: []string{}, want: map[string]int{}},
		{name: "repeats", in: []string{"a", "b", "a"}, want: map[string]int{"a": 2, "b": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.in)
			if got == nil || !maps.Equal(got, tt.want) {
				t.Fatalf("Count(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestTopN(t *testing.T) {
	tests := []struct {
		name string
		freq map[string]int
		n    int
		want []Pair
	}{
		{name: "nil map", freq: nil, n: 3, want: []Pair{}},
		{name: "n zero", freq: map[string]int{"a": 1}, n: 0, want: []Pair{}},
		{name: "n negative", freq: map[string]int{"a": 1}, n: -1, want: []Pair{}},
		{
			name: "count descending",
			freq: map[string]int{"a": 1, "b": 3, "c": 2},
			n:    3,
			want: []Pair{{"b", 3}, {"c", 2}, {"a", 1}},
		},
		{
			name: "ties alphabetical",
			freq: map[string]int{"c": 2, "a": 2, "b": 2},
			n:    3,
			want: []Pair{{"a", 2}, {"b", 2}, {"c", 2}},
		},
		{
			name: "tie at cut",
			freq: map[string]int{"z": 5, "c": 1, "b": 1},
			n:    2,
			want: []Pair{{"z", 5}, {"b", 1}},
		},
		{name: "n bigger than size", freq: map[string]int{"a": 1}, n: 10, want: []Pair{{"a", 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopN(tt.freq, tt.n)
			if got == nil || !slices.Equal(got, tt.want) {
				t.Fatalf("TopN(%v, %d) = %#v, want %#v", tt.freq, tt.n, got, tt.want)
			}
		})
	}
}

func TestDropStop(t *testing.T) {
	tests := []struct {
		name   string
		tokens []string
		stop   map[string]struct{}
		want   []string
	}{
		{name: "nil tokens", tokens: nil, stop: map[string]struct{}{"a": {}}, want: []string{}},
		{name: "nil stop", tokens: []string{"a", "b"}, stop: nil, want: []string{"a", "b"}},
		{name: "removes stop words", tokens: []string{"the", "cat", "a", "dog"}, stop: map[string]struct{}{"the": {}, "a": {}}, want: []string{"cat", "dog"}},
		{name: "all stop words", tokens: []string{"a", "a"}, stop: map[string]struct{}{"a": {}}, want: []string{}},
		{name: "keeps duplicates", tokens: []string{"go", "go"}, stop: map[string]struct{}{}, want: []string{"go", "go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := maps.Clone(tt.stop)
			got := DropStop(tt.tokens, tt.stop)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("DropStop(%q) = %q, want %q", tt.tokens, got, tt.want)
			}
			if !maps.Equal(tt.stop, orig) {
				t.Fatalf("stop map changed: %v, was %v", tt.stop, orig)
			}
		})
	}
}
