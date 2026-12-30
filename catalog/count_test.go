package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

func lectureSnapshot() []Book {
	return []Book{
		{ID: 42, Title: "The Gopher's Handbook", LoanDays: 0},
		{ID: 7, Title: "Concurrency in Practice", LoanDays: 30},
		{ID: 0, Title: "Data Structures Primer", LoanDays: 0},
		{ID: 18, Title: "Web Apps with Gin", LoanDays: 5},
		{ID: 23, Title: "Testing in Go", LoanDays: 0},
		{ID: 51, Title: "Databases for Gophers", LoanDays: 0},
	}
}

func TestCounts(t *testing.T) {
	tests := []struct {
		name  string
		books []Book
		want  int
	}{
		{
			name:  "empty",
			books: nil,
			want:  0,
		},
		{
			name: "all available",
			books: []Book{
				{ID: 1, Title: "A", LoanDays: 0},
				{ID: 2, Title: "B", LoanDays: 0},
				{ID: 3, Title: "C", LoanDays: 0},
			},
			want: 3,
		},
		{
			name: "all on loan",
			books: []Book{
				{ID: 1, Title: "A", LoanDays: 5},
				{ID: 2, Title: "B", LoanDays: 10},
			},
			want: 0,
		},
		{
			name: "only ID 0",
			books: []Book{
				{ID: 0, Title: "Zero", LoanDays: 0},
			},
			want: 1,
		},
		{
			name:  "lecture snapshot",
			books: lectureSnapshot(),
			want:  4,
		},
	}

	workerCounts := []int{1, 2, 8}
	for _, tc := range tests {
		for _, w := range workerCounts {
			t.Run(fmt.Sprintf("%s/workers=%d", tc.name, w), func(t *testing.T) {
				seq := Sequential(tc.books)
				if seq != tc.want {
					t.Fatalf("Sequential() = %d, want %d", seq, tc.want)
				}

				report := Collect(Run(tc.books, w, nil))
				if err := report.Verify(tc.books); err != nil {
					t.Fatalf("Verify() failed: %v", err)
				}
				if report.Available != seq {
					t.Fatalf("Channel Available = %d, Sequential = %d", report.Available, seq)
				}

				gotMutex := WithMutex(tc.books, w)
				if gotMutex != seq {
					t.Fatalf("WithMutex() = %d, Sequential = %d", gotMutex, seq)
				}
			})
		}
	}
}

func TestVerifyRejectsBadReports(t *testing.T) {
	books := lectureSnapshot()

	t.Run("missing ID", func(t *testing.T) {
		r := Collect(Run(books, 2, nil))
		delete(r.Seen, 51)
		r.Records--
		if err := r.Verify(books); err == nil {
			t.Fatal("expected Verify to reject report with missing ID")
		}
	})

	t.Run("duplicate ID", func(t *testing.T) {
		r := Collect(Run(books, 2, nil))
		r.Seen[42]++
		r.Records++
		if err := r.Verify(books); err == nil {
			t.Fatal("expected Verify to reject report with duplicate ID")
		}
	})

	t.Run("unexpected ID", func(t *testing.T) {
		r := Collect(Run(books, 2, nil))
		r.Seen[999] = 1
		r.Records++
		if err := r.Verify(books); err == nil {
			t.Fatal("expected Verify to reject report with unexpected ID")
		}
	})
}

func TestCountsPanicOnBadWorkers(t *testing.T) {
	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("%s did not panic with workers=0", name)
			}
		}()
		fn()
	}

	mustPanic("Run", func() {
		Run(lectureSnapshot(), 0, nil)
	})
	mustPanic("WithMutex", func() {
		WithMutex(lectureSnapshot(), 0)
	})
}

func TestCancelWithoutReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(lectureSnapshot(), 2, done)

		// Read nothing while workers block on sending results.
		synctest.Wait()

		close(done)
		synctest.Wait()

		select {
		case res, ok := <-results:
			if ok {
				t.Fatalf("received unexpected result %+v after cancellation with no reader", res)
			}
		default:
			t.Fatal("results channel is still open after done closed and synctest.Wait")
		}
	})
}

func TestCancelAfterOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		books := lectureSnapshot()
		done := make(chan struct{})
		results := Run(books, 2, done)

		if _, ok := <-results; !ok {
			t.Fatal("results closed before delivering the first result")
		}

		close(done)
		received := 1
		for range results {
			received++
		}
		if received > len(books) {
			t.Fatalf("received %d results, more than %d books", received, len(books))
		}
		synctest.Wait()
	})
}
