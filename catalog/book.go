package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Book represents a single record in the library catalog.
type Book struct {
	ID       int
	Title    string
	LoanDays int
}

// Available reports whether the book is not currently on loan.
func (b Book) Available() bool {
	return b.LoanDays == 0
}

// LoadCSV reads and validates catalog records from r.
// The first line must be the header id,title,loan_days.
func LoadCSV(r io.Reader) ([]Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // Check field counts explicitly for consistent line-numbered errors.

	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("line 1: missing header (expected id,title,loan_days)")
		}
		return nil, formatCSVError(err)
	}
	headerLine, _ := cr.FieldPos(0)
	if len(header) != 3 || header[0] != "id" || header[1] != "title" || header[2] != "loan_days" {
		return nil, fmt.Errorf("line %d: invalid header %q (expected id,title,loan_days)", headerLine, strings.Join(header, ","))
	}

	var books []Book
	seen := make(map[int]int) // book ID -> first line seen

	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, formatCSVError(err)
		}

		line, _ := cr.FieldPos(0)
		if len(rec) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 fields, got %d", line, len(rec))
		}

		id, err := strconv.Atoi(rec[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id %q (must be a whole number >= 0)", line, rec[0])
		}
		if firstLine, exists := seen[id]; exists {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, firstLine)
		}

		title := strings.TrimSpace(rec[1])
		if title == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}

		loanDays, err := strconv.Atoi(rec[2])
		if err != nil || loanDays < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days %q (must be a whole number >= 0)", line, rec[2])
		}

		seen[id] = line
		books = append(books, Book{
			ID:       id,
			Title:    title,
			LoanDays: loanDays,
		})
	}

	return books, nil
}

// Sequential counts available books in one loop and serves as the reference count.
func Sequential(books []Book) int {
	n := 0
	for _, b := range books {
		if b.Available() {
			n++
		}
	}
	return n
}

func formatCSVError(err error) error {
	var pe *csv.ParseError
	if errors.As(err, &pe) {
		return fmt.Errorf("line %d: %w", pe.Line, pe.Err)
	}
	return err
}
