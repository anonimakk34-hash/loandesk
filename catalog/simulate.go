package catalog

import "sync"

// Outcome records the result of a single borrow attempt.
type Outcome struct {
	Member string
	BookID int
	Err    error
}

// Summary aggregates borrow simulation outcomes.
type Summary struct {
	Borrowed  int            // attempts that succeeded
	Rejected  int            // attempts that failed
	PerMember map[string]int // successful borrows per member
}

// Simulate runs one goroutine per member, each attempting to borrow every ID
// in ids starting at its own index (wrapping around).
func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	if len(members) == 0 || len(ids) == 0 {
		return nil
	}

	ch := make(chan Outcome)
	var wg sync.WaitGroup

	for k, member := range members {
		wg.Go(func() {
			for step := range len(ids) {
				id := ids[(k+step)%len(ids)]
				ch <- Outcome{
					Member: member,
					BookID: id,
					Err:    reg.Borrow(id, member),
				}
			}
		})
	}

	// Coordinator: the only goroutine that closes ch.
	go func() {
		wg.Wait()
		close(ch)
	}()

	outcomes := make([]Outcome, 0, len(members)*len(ids))
	for o := range ch {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

// Summarize counts successful and rejected borrow attempts across outcomes.
func Summarize(outcomes []Outcome) Summary {
	s := Summary{
		PerMember: make(map[string]int),
	}
	for _, o := range outcomes {
		if o.Err == nil {
			s.Borrowed++
			s.PerMember[o.Member]++
		} else {
			s.Rejected++
		}
	}
	return s
}
