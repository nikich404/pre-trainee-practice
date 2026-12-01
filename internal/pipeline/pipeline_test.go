package pipeline

import (
	"slices"
	"testing"
)

// check сравнивает содержимое и отдельно различает nil и пустой слайс.
func check(t *testing.T, got, want []int) {
	t.Helper()
	if !slices.Equal(got, want) || (got == nil) != (want == nil) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDouble(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []int{}, want: []int{}},
		{name: "positives", in: []int{1, 2, 3}, want: []int{2, 4, 6}},
		{name: "negatives and zero", in: []int{-2, 0, 5}, want: []int{-4, 0, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check(t, Double(tt.in), tt.want)
		})
	}
}

func TestDoubleDoesNotAlias(t *testing.T) {
	base := []int{1, 2, 3, 4}
	orig := slices.Clone(base)

	got := Double(base[:2])
	got[0] = 99

	if !slices.Equal(base, orig) {
		t.Fatalf("Double aliased backing array: base=%v", base)
	}
}

func TestFilterMin(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		min  int
		want []int
	}{
		{name: "nil", in: nil, min: 0, want: nil},
		{name: "empty", in: []int{}, min: 0, want: []int{}},
		{name: "keeps equal to min", in: []int{1, 2, 3}, min: 2, want: []int{2, 3}},
		{name: "keeps order", in: []int{5, 1, 4}, min: 3, want: []int{5, 4}},
		{name: "none match", in: []int{1, 2}, min: 10, want: []int{}},
		{name: "negatives", in: []int{-5, -1, 0, -3}, min: -3, want: []int{-1, 0, -3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := slices.Clone(tt.in)
			got := FilterMin(tt.in, tt.min)
			check(t, got, tt.want)
			if len(got) > 0 {
				got[0] = 99
			}
			if !slices.Equal(tt.in, orig) {
				t.Fatalf("input changed: %v, was %v", tt.in, orig)
			}
		})
	}
}

func TestUniqueStable(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []int{}, want: []int{}},
		{name: "no dups", in: []int{3, 1, 2}, want: []int{3, 1, 2}},
		{name: "dups keep first", in: []int{2, 1, 2}, want: []int{2, 1}},
		{name: "all same", in: []int{7, 7, 7}, want: []int{7}},
		{name: "negatives", in: []int{-1, 1, -1, 0}, want: []int{-1, 1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := slices.Clone(tt.in)
			got := UniqueStable(tt.in)
			check(t, got, tt.want)
			if len(got) > 0 {
				got[0] = 99
			}
			if !slices.Equal(tt.in, orig) {
				t.Fatalf("input changed: %v, was %v", tt.in, orig)
			}
		})
	}
}
