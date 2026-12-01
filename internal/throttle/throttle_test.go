package throttle

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestRateLimitSlidingWindow(t *testing.T) {
	const (
		n      = 15
		perSec = 5
	)

	var (
		mu    sync.Mutex
		stamp []time.Time
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		stamp = append(stamp, time.Now())
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res := Do(context.Background(), srv.Client(), srv.URL, n, perSec, 0)

	if len(res) != n {
		t.Fatalf("len(res) = %d, want %d", len(res), n)
	}
	for i, r := range res {
		if r.ID != i || r.Err != nil || r.Status != 200 || r.Attempts != 1 {
			t.Fatalf("res[%d] = %+v", i, r)
		}
	}

	mu.Lock()
	ts := append([]time.Time(nil), stamp...)
	mu.Unlock()

	if len(ts) != n {
		t.Fatalf("server saw %d requests, want %d", len(ts), n)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })

	for i := range ts {
		end := ts[i].Add(time.Second)
		count := 0
		for j := i; j < len(ts) && ts[j].Before(end); j++ {
			count++
		}
		if count > perSec {
			t.Fatalf("window starting at stamp %d holds %d requests, limit %d", i, count, perSec)
		}
	}
}

func TestBasicAllOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	start := time.Now()
	res := Do(context.Background(), srv.Client(), srv.URL, 8, 4, 0)
	elapsed := time.Since(start)

	if len(res) != 8 {
		t.Fatalf("len = %d, want 8", len(res))
	}
	for i, r := range res {
		if r.ID != i || r.Err != nil || r.Status != 200 || r.Attempts != 1 {
			t.Fatalf("res[%d] = %+v", i, r)
		}
	}
	if elapsed < 1500*time.Millisecond {
		t.Fatalf("finished in %v, want >= 1.5s (rate limit not applied)", elapsed)
	}
}

func newFlakyServer() (*httptest.Server, func(key string) int) {
	var (
		mu    sync.Mutex
		calls = map[string]int{}
	)
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls[r.URL.RawQuery]++
		c := calls[r.URL.RawQuery]
		mu.Unlock()
		if r.URL.Query().Get("fail") == "1" && c == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return httptest.NewServer(mux), func(key string) int {
		mu.Lock()
		defer mu.Unlock()
		return calls[key]
	}
}

func TestRetryAfter500(t *testing.T) {
	srv, calls := newFlakyServer()
	defer srv.Close()

	res := Do(context.Background(), srv.Client(), srv.URL+"/?fail=1", 1, 10, 2)

	if len(res) != 1 {
		t.Fatalf("len = %d, want 1", len(res))
	}
	r := res[0]
	if r.Err != nil || r.Status != 200 || r.Attempts != 2 {
		t.Fatalf("res = %+v, want Status 200, Attempts 2, Err nil", r)
	}
	if got := calls("fail=1"); got != 2 {
		t.Fatalf("server calls = %d, want 2", got)
	}
}

func TestOtherRouteAlways200(t *testing.T) {
	srv, _ := newFlakyServer()
	defer srv.Close()

	res := Do(context.Background(), srv.Client(), srv.URL+"/ok", 3, 10, 2)
	for i, r := range res {
		if r.Err != nil || r.Status != 200 || r.Attempts != 1 {
			t.Fatalf("res[%d] = %+v", i, r)
		}
	}
}

func TestAlways500(t *testing.T) {
	var (
		mu   sync.Mutex
		hits int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	res := Do(context.Background(), srv.Client(), srv.URL, 1, 20, 2)

	r := res[0]
	if r.Attempts != 3 {
		t.Fatalf("Attempts = %d, want 3", r.Attempts)
	}
	if r.Status != 500 && r.Err == nil {
		t.Fatalf("want final failure (Status 500 or Err), got %+v", r)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 3 {
		t.Fatalf("server hits = %d, want 3", hits)
	}
}

func TestNoRetryOn404(t *testing.T) {
	var (
		mu   sync.Mutex
		hits int
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		http.NotFound(w, r)
	}))
	defer srv.Close()

	res := Do(context.Background(), srv.Client(), srv.URL, 1, 20, 5)

	r := res[0]
	if r.Attempts != 1 || r.Status != 404 {
		t.Fatalf("res = %+v, want Attempts 1, Status 404", r)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1", hits)
	}
}

func TestRetryOnNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // порт закрыт: любой запрос даст сетевую ошибку

	res := Do(context.Background(), http.DefaultClient, url, 1, 20, 2)

	r := res[0]
	if r.Err == nil {
		t.Fatalf("want network error, got %+v", r)
	}
	if r.Attempts != 3 {
		t.Fatalf("Attempts = %d, want 3", r.Attempts)
	}
}

func TestContextTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	before := runtime.NumGoroutine()

	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	const n = 10
	res := Do(ctx, srv.Client(), srv.URL, n, 1, 0)

	if len(res) != n {
		t.Fatalf("len = %d, want %d", len(res), n)
	}
	last := res[n-1]
	if !errors.Is(last.Err, context.DeadlineExceeded) {
		t.Fatalf("last.Err = %v, want DeadlineExceeded", last.Err)
	}
	failed := 0
	for i, r := range res {
		if r.ID != i {
			t.Fatalf("res[%d].ID = %d", i, r.ID)
		}
		if r.Err != nil {
			failed++
			if !errors.Is(r.Err, context.DeadlineExceeded) && !errors.Is(r.Err, context.Canceled) {
				t.Fatalf("res[%d].Err = %v, want context error", i, r.Err)
			}
		}
	}
	if failed == 0 || failed == n {
		t.Fatalf("failed = %d of %d, want some ok and some context errors", failed, n)
	}

	srv.Close()
	srv.Client().CloseIdleConnections()
	time.Sleep(100 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("goroutine leak: before=%d after=%d", before, after)
	}
}

func TestZeroAndNegativeN(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("server must not be called")
	}))
	defer srv.Close()

	for _, n := range []int{0, -5} {
		res := Do(context.Background(), srv.Client(), srv.URL, n, 5, 1)
		if res == nil || len(res) != 0 {
			t.Fatalf("n=%d: res = %v, want empty non-nil slice", n, res)
		}
	}
}

func TestPerSecBelowOneBecomesOne(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	start := time.Now()
	res := Do(context.Background(), srv.Client(), srv.URL, 2, 0, 0)
	elapsed := time.Since(start)

	for i, r := range res {
		if r.Err != nil || r.Status != 200 {
			t.Fatalf("res[%d] = %+v", i, r)
		}
	}
	if elapsed < 900*time.Millisecond {
		t.Fatalf("finished in %v, want >= ~1s", elapsed)
	}
}
