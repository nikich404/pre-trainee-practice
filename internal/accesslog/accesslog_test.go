package accesslog

import (
	"maps"
	"slices"
	"testing"
)

func TestParseLine(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		want   Line
		wantOK bool
	}{
		{name: "valid", in: "10.0.0.1 GET /home 200 512", want: Line{"10.0.0.1", "GET", "/home", 200, 512}, wantOK: true},
		{name: "empty", in: ""},
		{name: "blank", in: " \t "},
		{name: "comment", in: "# comment"},
		{name: "indented comment", in: " \t# 1.1.1.1 GET / 200 1"},
		{name: "too few fields", in: "1.1.1.1 GET / 200"},
		{name: "too many fields", in: "1.1.1.1 GET / 200 1 extra"},
		{name: "double space", in: "1.1.1.1  GET / 200 1"},
		{name: "empty method", in: "1.1.1.1  / 200 1"},
		{name: "path without slash", in: "1.1.1.1 GET home 200 1"},
		{name: "bad status", in: "1.1.1.1 GET / OK 1"},
		{name: "bad bytes", in: "1.1.1.1 GET / 200 many"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseLine(tt.in)
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("ParseLine(%q) = %+v, %v; want %+v, %v", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	const log = "# header\n" +
		"1.1.1.1 GET /b 200 10\n" +
		"2.2.2.2 GET /a 404 0\n" +
		"\n" +
		"1.1.1.1 POST /c 200 5\n" +
		"1.1.1.1 GET /c 200 5\n" +
		"broken line\n"

	tests := []struct {
		name string
		text string
		topN int
		want Summary
	}{
		{name: "empty text", text: "", topN: 3, want: Summary{}},
		{name: "single newline is one blank line", text: "\n", topN: 3, want: Summary{Skipped: 1}},
		{
			name: "only comments",
			text: "# a\n# b\n",
			topN: 3,
			want: Summary{Skipped: 2},
		},
		{
			name: "mixed log with ties",
			text: log,
			topN: 10,
			want: Summary{
				Parsed: 4, Skipped: 3, UniqueIPs: 2,
				ByStatus: map[int]int{200: 3, 404: 1},
				TopPaths: []PathCount{{"/c", 2}, {"/a", 1}, {"/b", 1}},
			},
		},
		{
			name: "tie at cut",
			text: log,
			topN: 2,
			want: Summary{
				Parsed: 4, Skipped: 3, UniqueIPs: 2,
				ByStatus: map[int]int{200: 3, 404: 1},
				TopPaths: []PathCount{{"/c", 2}, {"/a", 1}},
			},
		},
		{
			name: "topN zero",
			text: "1.1.1.1 GET / 200 1",
			topN: 0,
			want: Summary{Parsed: 1, UniqueIPs: 1, ByStatus: map[int]int{200: 1}},
		},
		{
			name: "topN negative",
			text: "1.1.1.1 GET / 200 1",
			topN: -1,
			want: Summary{Parsed: 1, UniqueIPs: 1, ByStatus: map[int]int{200: 1}},
		},
		{
			name: "CRLF",
			text: "1.1.1.1 GET / 200 1\r\n",
			topN: 1,
			want: Summary{
				Parsed: 1, UniqueIPs: 1,
				ByStatus: map[int]int{200: 1},
				TopPaths: []PathCount{{"/", 1}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Summarize(tt.text, tt.topN)
			if got.Parsed != tt.want.Parsed || got.Skipped != tt.want.Skipped || got.UniqueIPs != tt.want.UniqueIPs {
				t.Errorf("parsed/skipped/ips = %d/%d/%d, want %d/%d/%d",
					got.Parsed, got.Skipped, got.UniqueIPs,
					tt.want.Parsed, tt.want.Skipped, tt.want.UniqueIPs)
			}
			if got.ByStatus == nil || !maps.Equal(got.ByStatus, tt.want.ByStatus) {
				t.Errorf("ByStatus = %#v, want %v", got.ByStatus, tt.want.ByStatus)
			}
			if got.TopPaths == nil || !slices.Equal(got.TopPaths, tt.want.TopPaths) {
				t.Errorf("TopPaths = %#v, want %v", got.TopPaths, tt.want.TopPaths)
			}
		})
	}
}
