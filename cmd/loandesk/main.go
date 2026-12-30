package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/anonimakk34-hash/loandesk/catalog"
)

func main() {
	file := flag.String("file", "books.csv", "path to the catalog CSV file")
	workers := flag.Int("workers", 4, "number of counting workers")
	members := flag.Int("members", 3, "number of members in the borrow simulation")
	flag.Parse()

	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintf(os.Stderr, "loandesk: %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("members must be at least 1, got %d", members)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	seq := catalog.Sequential(books)
	report := catalog.Collect(catalog.Run(books, workers, nil))
	if err := report.Verify(books); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	mutexCount := catalog.WithMutex(books, workers)
	if report.Available != seq || mutexCount != seq {
		return fmt.Errorf("counts disagree: sequential=%d channel=%d mutex=%d", seq, report.Available, mutexCount)
	}

	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)
	fmt.Fprintf(w, "Records %d\n", report.Records)
	fmt.Fprintf(w, "Sequential %d\n", seq)
	fmt.Fprintf(w, "Channel %d\n", report.Available)
	fmt.Fprintf(w, "Mutex %d\n", mutexCount)
	fmt.Fprintln(w, "Every ID seen once: true")

	// Cancelled run: take one result, close done, drain, never print its partial count.
	done := make(chan struct{})
	cancelResults := catalog.Run(books, workers, done)
	<-cancelResults
	close(done)
	for range cancelResults {
		// Discard remaining values until the coordinator closes cancelResults.
	}
	fmt.Fprintln(w, "Cancelled run stopped")

	memberNames := make([]string, members)
	for i := range members {
		memberNames[i] = fmt.Sprintf("member-%d", i+1)
	}
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}

	reg := catalog.NewRegistry(books)
	outcomes := catalog.Simulate(reg, memberNames, ids)
	summary := catalog.Summarize(outcomes)
	availAfterSim := reg.Available()

	for _, o := range outcomes {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return fmt.Errorf("return book %d by %s: %w", o.BookID, o.Member, err)
			}
		}
	}
	availAfterReturns := reg.Available()

	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(ids))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintf(w, "Available after simulation %d\n", availAfterSim)
	fmt.Fprintf(w, "Available after returns %d\n", availAfterReturns)
	return nil
}
