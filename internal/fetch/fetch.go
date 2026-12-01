package fetch

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Result struct {
	URL      string
	Status   int    // 0 if no response
	Title    string // first <title>...</title>, trimmed, optional empty
	Duration time.Duration
	Err      error
}

type Stats struct {
	Total      int
	OK         int
	Failed     int
	Average    time.Duration // of successful requests only; 0 if none
	FastestURL string
	SlowestURL string
}

func Fetch(ctx context.Context, client *http.Client, urls []string, limit int) []Result {

	var wg sync.WaitGroup
	if limit < 1 {
		limit = 1
	}
	if client == nil {
		client = http.DefaultClient
	}

	res := make([]Result, len(urls))

	q := make(chan struct{}, limit)

	for i, url := range urls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q <- struct{}{}
			defer func() { <-q }()
			res[i] = fetchOne(ctx, client, url)
		}()
	}
	wg.Wait()
	return res
}
func Summarize(results []Result) Stats {

	var total, fastest, slowest time.Duration
	var stats Stats
	stats.Total = len(results)
	for _, r := range results {
		if r.Err != nil || r.Status < 200 || r.Status >= 300 {
			stats.Failed++
			continue
		}
		stats.OK++
		total += r.Duration

		if stats.OK == 1 || r.Duration < fastest {
			fastest = r.Duration
			stats.FastestURL = r.URL
		}
		if stats.OK == 1 || r.Duration > slowest {
			slowest = r.Duration
			stats.SlowestURL = r.URL
		}
		if stats.OK > 0 {
			stats.Average = total / time.Duration(stats.OK)
		}
	}
	return stats
}

var titleRe = regexp.MustCompile(`(?is)<title>(.*?)</title>`)

func fetchOne(ctx context.Context, client *http.Client, url string) (res Result) {
	res.URL = url

	if err := ctx.Err(); err != nil {
		res.Err = err
		return res
	}

	start := time.Now()
	defer func() {
		res.Duration = time.Since(start)
	}()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		res.Err = err
		return res
	}

	resp, err := client.Do(req)
	if err != nil {
		res.Err = err
		return res
	}

	defer resp.Body.Close()
	res.Status = resp.StatusCode

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		res.Err = err
		return res
	}

	if m := titleRe.FindSubmatch(data); m != nil {
		res.Title = strings.TrimSpace(string(m[1]))
	}

	return res
}
