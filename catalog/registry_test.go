package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistryErrors(t *testing.T) {
	reg := NewRegistry(lectureSnapshot())

	if got, want := reg.Total(), 6; got != want {
		t.Fatalf("Total() = %d, want %d", got, want)
	}
	if got, want := reg.Available(), 4; got != want {
		t.Fatalf("Available() = %d, want %d", got, want)
	}

	if err := reg.Borrow(999, "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Borrow unknown: got %v, want ErrNotFound", err)
	}
	if err := reg.Return(999, "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Return unknown: got %v, want ErrNotFound", err)
	}

	if holder, ok := reg.Holder(7); !ok || holder != EarlierLoan {
		t.Fatalf("Holder(7) = (%q, %v), want (%q, true)", holder, ok, EarlierLoan)
	}
	if err := reg.Borrow(7, "alice"); !errors.Is(err, ErrOnLoan) {
		t.Fatalf("Borrow earlier loan: got %v, want ErrOnLoan", err)
	}
	if err := reg.Return(7, "alice"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return earlier loan as alice: got %v, want ErrNotBorrowed", err)
	}

	if err := reg.Return(0, "alice"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return available book: got %v, want ErrNotBorrowed", err)
	}

	if err := reg.Borrow(0, "alice"); err != nil {
		t.Fatalf("Borrow(0, alice) failed: %v", err)
	}
	if holder, ok := reg.Holder(0); !ok || holder != "alice" {
		t.Fatalf("Holder(0) = (%q, %v), want (\"alice\", true)", holder, ok)
	}
	if got, want := reg.Available(), 3; got != want {
		t.Fatalf("Available() after borrow = %d, want %d", got, want)
	}
	if err := reg.Borrow(0, "bob"); !errors.Is(err, ErrOnLoan) {
		t.Fatalf("Borrow already-held book: got %v, want ErrOnLoan", err)
	}
	if err := reg.Return(0, "bob"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return by wrong member: got %v, want ErrNotBorrowed", err)
	}

	if err := reg.Return(0, "alice"); err != nil {
		t.Fatalf("Return(0, alice) failed: %v", err)
	}
	if holder, ok := reg.Holder(0); ok || holder != "" {
		t.Fatalf("Holder(0) after return = (%q, %v), want (\"\", false)", holder, ok)
	}
	if got, want := reg.Available(), 4; got != want {
		t.Fatalf("Available() after return = %d, want %d", got, want)
	}
}

func TestRegistryConcurrentBorrow(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 0, Title: "Data Structures Primer", LoanDays: 0}})

	const borrowers = 100
	start := make(chan struct{})
	type attempt struct {
		member string
		err    error
	}
	ch := make(chan attempt, borrowers)

	var wg sync.WaitGroup
	for i := range borrowers {
		member := fmt.Sprintf("member-%d", i)
		wg.Go(func() {
			<-start
			ch <- attempt{member: member, err: reg.Borrow(0, member)}
		})
	}
	close(start)
	wg.Wait()
	close(ch)

	var (
		wins   int
		winner string
	)
	for a := range ch {
		if a.err == nil {
			wins++
			winner = a.member
			continue
		}
		if !errors.Is(a.err, ErrOnLoan) {
			t.Fatalf("unexpected error for %s: %v", a.member, a.err)
		}
	}

	if wins != 1 {
		t.Fatalf("got %d successful borrows, want 1", wins)
	}
	if holder, ok := reg.Holder(0); !ok || holder != winner {
		t.Fatalf("Holder(0) = (%q, %v), want (%q, true)", holder, ok, winner)
	}
	if reg.Available() != 0 {
		t.Fatalf("Available() = %d, want 0", reg.Available())
	}
}
