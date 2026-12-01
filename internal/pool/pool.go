package pool

import (
	"bufio"
	"cmp"
	"context"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/nikich404/pre-trainee-practice/internal/accesslog"
)

type Job struct {
	ID   int
	Path string
}

type FileResult struct {
	JobID   int
	Path    string
	Parsed  int
	Skipped int
	Err     error
	Elapsed time.Duration
}

type Aggregate struct {
	Files     int
	Parsed    int
	Skipped   int
	ByStatus  map[int]int
	TopPaths  []accesslog.PathCount // top 5, same tie-break as Stage 2
	PerWorker map[int]int           // worker id -> jobs completed
}

func Run(ctx context.Context, workers int, jobs []Job) (Aggregate, []FileResult) {
	if workers < 1 {
		workers = 1
	}

	results := make([]FileResult, len(jobs))
	agg := Aggregate{
		Files:     len(jobs),
		ByStatus:  map[int]int{},
		PerWorker: make(map[int]int, workers),
	}
	paths := map[string]int{}

	queue := make(chan int) // индексы в слайсе jobs
	var mu sync.Mutex       // защищает agg и paths
	var wg sync.WaitGroup

	for id := 0; id <= workers; id++ {
		mu.Lock()
		agg.PerWorker[id] = 0
		mu.Unlock()
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range queue {
				job := jobs[i]
				if err := ctx.Err(); err != nil {
					results[i] = FileResult{
						JobID: job.ID,
						Path:  job.Path,
						Err:   err,
					}
					continue
				}

				res, statuses, filePaths := processFile(job)
				results[i] = res
				mu.Lock()
				agg.Parsed += res.Parsed
				agg.Skipped += res.Skipped
				for status, n := range statuses {
					agg.ByStatus[status] += n
				}
				for path, n := range filePaths {
					paths[path] += n
				}
				agg.PerWorker[id]++
				mu.Unlock()
			}
		}()
	}

	for i := range jobs {
		queue <- i
	}
	close(queue)
	wg.Wait()

	agg.TopPaths = topPaths(paths, 5)
	return agg, results
}

func topPaths(paths map[string]int, n int) []accesslog.PathCount {
	list := make([]accesslog.PathCount, 0, len(paths))
	for path, count := range paths {
		list = append(list, accesslog.PathCount{Path: path, Count: count})
	}
	slices.SortFunc(list, func(a, b accesslog.PathCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Path, b.Path))
	})
	return list[:min(n, len(list))]
}

func processFile(job Job) (res FileResult, statuses map[int]int, paths map[string]int) {

	res = FileResult{JobID: job.ID, Path: job.Path}
	start := time.Now()
	defer func() { res.Elapsed = time.Since(start) }()

	f, err := os.Open(job.Path)
	if err != nil {
		res.Err = err
		return res, nil, nil
	}
	defer f.Close()
	statuses = map[int]int{}
	paths = map[string]int{}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		entry, ok := accesslog.ParseLine(sc.Text())
		if !ok {
			res.Skipped++
			continue
		}

		res.Parsed++
		statuses[entry.Status]++
		paths[entry.Path]++
		if err := sc.Err(); err != nil {
			res.Err = err
			res.Parsed, res.Skipped = 0, 0
			return res, nil, nil
		}
	}
	return res, statuses, paths
}
