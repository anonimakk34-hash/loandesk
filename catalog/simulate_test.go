package catalog

import (
	"errors"
	"fmt"
	"testing"
)

func fullCatalog() []Book {
	return []Book{
		{ID: 42, Title: "The Gopher's Handbook", LoanDays: 0},
		{ID: 7, Title: "Concurrency in Practice", LoanDays: 30},
		{ID: 0, Title: "Data Structures Primer", LoanDays: 0},
		{ID: 18, Title: "Web Apps with Gin", LoanDays: 5},
		{ID: 23, Title: "Testing in Go", LoanDays: 0},
		{ID: 51, Title: "Databases for Gophers", LoanDays: 0},
		{ID: 3, Title: "Clean Go Code", LoanDays: 14},
		{ID: 64, Title: "Networking Basics", LoanDays: 0},
		{ID: 12, Title: "Command Line Tools", LoanDays: 7},
		{ID: 77, Title: "Distributed Systems Notes", LoanDays: 0},
		{ID: 90, Title: "Compilers Made Simple", LoanDays: 21},
		{ID: 5, Title: "Go Patterns", LoanDays: 0},
	}
}

func TestSimulate(t *testing.T) {
	books := fullCatalog()
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}

	for _, memberCount := range []int{1, 3, 8} {
		t.Run(fmt.Sprintf("members=%d", memberCount), func(t *testing.T) {
			members := make([]string, memberCount)
			for i := range memberCount {
				members[i] = fmt.Sprintf("member-%d", i+1)
			}

			reg := NewRegistry(books)
			outcomes := Simulate(reg, members, ids)
			summary := Summarize(outcomes)

			wantTotal := memberCount * len(ids)
			if len(outcomes) != wantTotal {
				t.Fatalf("got %d outcomes, want %d", len(outcomes), wantTotal)
			}
			if summary.Borrowed != 7 {
				t.Fatalf("Borrowed = %d, want 7", summary.Borrowed)
			}
			if summary.Rejected != wantTotal-7 {
				t.Fatalf("Rejected = %d, want %d", summary.Rejected, wantTotal-7)
			}

			perMemberTotal := 0
			for _, n := range summary.PerMember {
				perMemberTotal += n
			}
			if perMemberTotal != summary.Borrowed {
				t.Fatalf("sum(PerMember) = %d, Borrowed = %d", perMemberTotal, summary.Borrowed)
			}

			winners := make(map[int]string)
			for _, o := range outcomes {
				if o.Err == nil {
					if prev, exists := winners[o.BookID]; exists {
						t.Fatalf("book %d lent twice: to %s and %s", o.BookID, prev, o.Member)
					}
					winners[o.BookID] = o.Member
					continue
				}
				if !errors.Is(o.Err, ErrOnLoan) {
					t.Fatalf("unexpected error for member %s, book %d: %v", o.Member, o.BookID, o.Err)
				}
			}

			for _, b := range books {
				holder, ok := reg.Holder(b.ID)
				if !ok {
					t.Fatalf("book %d has no holder after simulation", b.ID)
				}
				if b.LoanDays > 0 {
					if holder != EarlierLoan {
						t.Fatalf("book %d holder = %q, want %q", b.ID, holder, EarlierLoan)
					}
					continue
				}
				winner, exists := winners[b.ID]
				if !exists {
					t.Fatalf("available book %d had no winning outcome", b.ID)
				}
				if holder != winner {
					t.Fatalf("book %d holder = %q, outcome winner = %q", b.ID, holder, winner)
				}
			}

			if reg.Available() != 0 {
				t.Fatalf("Available() after simulation = %d, want 0", reg.Available())
			}
		})
	}
}
