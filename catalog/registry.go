package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

// Registry tracks active book loans safely across concurrent goroutines.
type Registry struct {
	books map[int]struct{} // immutable set of known book IDs after NewRegistry

	mu    sync.Mutex     // protects loans
	loans map[int]string // book ID -> current holder (absent when available)
}

// NewRegistry creates a Registry initialized from books.
// Books with LoanDays > 0 start on loan to EarlierLoan.
func NewRegistry(books []Book) *Registry {
	reg := &Registry{
		books: make(map[int]struct{}, len(books)),
		loans: make(map[int]string),
	}
	for _, b := range books {
		reg.books[b.ID] = struct{}{}
		if b.LoanDays > 0 {
			reg.loans[b.ID] = EarlierLoan
		}
	}
	return reg
}

// Borrow assigns book id to member if it exists and is currently available.
func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

// Return marks book id as available if it exists and is held by member.
func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	holder, onLoan := r.loans[id]
	if !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

// Holder reports the member currently holding book id and whether it is on loan.
func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	holder, ok := r.loans[id]
	return holder, ok
}

// Available returns the number of books not currently on loan.
func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.books) - len(r.loans)
}

// Total returns the total number of books in the registry.
func (r *Registry) Total() int {
	return len(r.books)
}
