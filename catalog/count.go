package catalog

import (
	"fmt"
	"sync"
)

// Result holds the availability check result for one book.
type Result struct {
	ID        int
	Available bool
}

// Report summarizes all results collected from a pipeline run.
type Report struct {
	Records   int         // results received
	Available int         // results with Available == true
	Seen      map[int]int // results received for each book ID
}

// Run starts one producer, the given number of workers, and a coordinator that
// closes the returned channel once all goroutines exit. Closing done cancels
// the run; a nil done channel disables cancellation.
func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.Run: workers must be at least 1, got %d", workers))
	}

	jobs := make(chan Book)
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Go(func() {
		feed(books, jobs, done)
	})
	for range workers {
		wg.Go(func() {
			worker(jobs, results, done)
		})
	}

	// Coordinator: the only goroutine that closes results.
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case <-done:
			return
		case jobs <- b:
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		res := Result{
			ID:        b.ID,
			Available: b.Available(),
		}
		select {
		case <-done:
			return
		case results <- res:
		}
	}
}

// Collect reads from results until it is closed and builds a Report.
// Only the calling goroutine writes to the report, so no mutex is required.
func Collect(results <-chan Result) Report {
	r := Report{
		Seen: make(map[int]int),
	}
	for res := range results {
		r.Records++
		if res.Available {
			r.Available++
		}
		r.Seen[res.ID]++
	}
	return r
}

// Verify checks that r contains exactly one result for every book in books,
// no duplicate or unexpected IDs, and the same available count as Sequential.
func (r Report) Verify(books []Book) error {
	expected := make(map[int]struct{}, len(books))
	for _, b := range books {
		expected[b.ID] = struct{}{}
		count := r.Seen[b.ID]
		if count == 0 {
			return fmt.Errorf("missing result for book id %d", b.ID)
		}
		if count > 1 {
			return fmt.Errorf("duplicate result for book id %d (seen %d times)", b.ID, count)
		}
	}

	for id, count := range r.Seen {
		if _, ok := expected[id]; !ok {
			return fmt.Errorf("unexpected result for book id %d (seen %d times)", id, count)
		}
	}

	if r.Records != len(books) {
		return fmt.Errorf("expected %d records, got %d", len(books), r.Records)
	}

	want := Sequential(books)
	if r.Available != want {
		return fmt.Errorf("expected %d available books, got %d", want, r.Available)
	}

	return nil
}

// WithMutex counts available books using workers that stride across books
// and guard increments of one shared counter with one mutex.
func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.WithMutex: workers must be at least 1, got %d", workers))
	}

	var (
		mu sync.Mutex
		wg sync.WaitGroup
		n  int
	)

	for start := range workers {
		wg.Go(func() {
			for i := start; i < len(books); i += workers {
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
