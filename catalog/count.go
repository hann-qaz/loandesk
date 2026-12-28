package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}
type Report struct {
	Records, Available int
	Seen               map[int]int
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}
func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		select {
		case results <- Result{b.ID, b.Available()}:
		case <-done:
			return
		}
	}
}
func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	jobs := make(chan Book)
	results := make(chan Result)
	var wg sync.WaitGroup
	wg.Go(func() { feed(books, jobs, done) })
	for range workers {
		wg.Go(func() { worker(jobs, results, done) })
	}
	go func() { wg.Wait(); close(results) }()
	return results
}
func Collect(results <-chan Result) Report {
	r := Report{Seen: make(map[int]int)}
	for v := range results {
		r.Records++
		r.Seen[v.ID]++
		if v.Available {
			r.Available++
		}
	}
	return r
}
func (r Report) Verify(books []Book) error {
	if r.Records != len(books) || len(r.Seen) != len(books) {
		return fmt.Errorf("wrong record or ID count")
	}
	for _, b := range books {
		if r.Seen[b.ID] != 1 {
			return fmt.Errorf("id %d seen %d times", b.ID, r.Seen[b.ID])
		}
	}
	if r.Available != Sequential(books) {
		return fmt.Errorf("wrong available count")
	}
	return nil
}
func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic("workers must be at least 1")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					n++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return n
}
