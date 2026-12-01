package throttle

import (
	"context"
	"net/http"
	"time"
)

type Response struct {
	ID        int
	Status    int
	Attempts  int
	Duration  time.Duration
	StartedAt time.Time
	Err       error
}

func Do(ctx context.Context, client *http.Client, url string, n int, perSec int, retries int) []Response {
	if perSec < 1 {
		perSec = 1
	}
	if n < 0 {
		n = 0
	}
	if retries < 0 {
		retries = 0
	}
	results := make([]Response, n)
	if n == 0 {
		return results
	}

	ticker := time.NewTicker(time.Second / time.Duration(perSec))
	defer ticker.Stop()

	for id := 0; id < n; id++ {
		res := Response{ID: id}

	attemptLoop:
		for attempt := 0; attempt <= retries; attempt++ {
			select {
			case <-ticker.C:
			case <-ctx.Done():
				res.Err = ctx.Err()
				break attemptLoop
			}

			if res.Attempts == 0 {
				res.StartedAt = time.Now()
			}
			res.Attempts++

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				res.Err = err
				break
			}

			resp, err := client.Do(req)
			if err != nil {
				res.Err = err
				res.Status = 0
				if ctx.Err() != nil {
					break
				}
				continue
			}
			resp.Body.Close()

			res.Status = resp.StatusCode
			res.Err = nil
			if resp.StatusCode >= 500 {
				continue
			}
			break
		}

		if !res.StartedAt.IsZero() {
			res.Duration = time.Since(res.StartedAt)
		}
		results[id] = res
	}

	return results
}