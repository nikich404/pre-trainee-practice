package wordcount

import (
	"strings"
	"testing"
)

// joinPlus and joinBuilder exist only for the benchmark lesson.
func joinPlus(parts []string) string {
	var s string
	for _, p := range parts {
		s += p
	}
	return s
}

func joinBuilder(parts []string) string {
	var b strings.Builder
	size := 0
	for _, p := range parts {
		size += len(p)
	}
	b.Grow(size)
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

const paragraph = "The quick brown fox jumps over the lazy dog. " +
	"Go makes it Simple to measure Allocations, so run the Benchmark twice! "

// Sinks keep the compiler from removing the measured calls.
var (
	sinkTokens []string
	sinkCount  map[string]int
	sinkString string
)

// benchText returns about 50 KiB of text.
func benchText() string {
	return strings.Repeat(paragraph, 50*1024/len(paragraph)+1)
}

func TestJoinsEqual(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  string
	}{
		{name: "nil", parts: nil, want: ""},
		{name: "one", parts: []string{"go"}, want: "go"},
		{name: "several", parts: []string{"a", "", "bc", "мир"}, want: "abcмир"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := joinPlus(tt.parts); got != tt.want {
				t.Errorf("joinPlus = %q, want %q", got, tt.want)
			}
			if got := joinBuilder(tt.parts); got != tt.want {
				t.Errorf("joinBuilder = %q, want %q", got, tt.want)
			}
		})
	}
}

func BenchmarkTokens(b *testing.B) {
	s := benchText()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkTokens = Tokens(s)
	}
}

func BenchmarkCount(b *testing.B) {
	tokens := Tokens(benchText())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkCount = Count(tokens)
	}
}

func BenchmarkJoinPlus(b *testing.B) {
	parts := Tokens(benchText())[:1000]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkString = joinPlus(parts)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	parts := Tokens(benchText())[:1000]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkString = joinBuilder(parts)
	}
}
