package catalog

import (
	"strings"
	"testing"
)

func TestLoadCSVValid(t *testing.T) {
	input := strings.Join([]string{
		"id,title,loan_days",
		"42,The Gopher's Handbook,0",
		"7,Concurrency in Practice,30",
		"0,Data Structures Primer,0",
	}, "\n")

	books, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadCSV returned unexpected error: %v", err)
	}
	if len(books) != 3 {
		t.Fatalf("got %d books, want 3", len(books))
	}

	if books[0].ID != 42 || books[0].Title != "The Gopher's Handbook" || !books[0].Available() {
		t.Fatalf("unexpected first book: %+v", books[0])
	}
	if books[1].ID != 7 || books[1].LoanDays != 30 || books[1].Available() {
		t.Fatalf("unexpected second book: %+v", books[1])
	}
	if books[2].ID != 0 || !books[2].Available() {
		t.Fatalf("expected ID 0 to be valid and available, got %+v", books[2])
	}
}

func TestLoadCSVInvalid(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantSubstr string
	}{
		{
			name:       "empty input",
			input:      "",
			wantSubstr: "line 1:",
		},
		{
			name:       "wrong header",
			input:      "id,name,loan_days\n1,Book,0\n",
			wantSubstr: "line 1:",
		},
		{
			name:       "header wrong field count",
			input:      "id,title\n1,Book\n",
			wantSubstr: "line 1:",
		},
		{
			name:       "too few fields",
			input:      "id,title,loan_days\n1,Book\n",
			wantSubstr: "line 2:",
		},
		{
			name:       "too many fields",
			input:      "id,title,loan_days\n1,Book,0\n2,Other,1,extra\n",
			wantSubstr: "line 3:",
		},
		{
			name:       "non-integer id",
			input:      "id,title,loan_days\nabc,Book,0\n",
			wantSubstr: "line 2:",
		},
		{
			name:       "negative id",
			input:      "id,title,loan_days\n1,Book,0\n-5,Other,0\n",
			wantSubstr: "line 3:",
		},
		{
			name:       "duplicate id",
			input:      "id,title,loan_days\n7,First,30\n1,Second,0\n7,Dup,0\n",
			wantSubstr: "line 4: duplicate id 7 (first seen on line 2)",
		},
		{
			name:       "empty title",
			input:      "id,title,loan_days\n1,,0\n",
			wantSubstr: "line 2:",
		},
		{
			name:       "whitespace title",
			input:      "id,title,loan_days\n1,Book,0\n2,   ,0\n",
			wantSubstr: "line 3:",
		},
		{
			name:       "non-integer loan_days",
			input:      "id,title,loan_days\n1,Book,ten\n",
			wantSubstr: "line 2:",
		},
		{
			name:       "negative loan_days",
			input:      "id,title,loan_days\n1,Book,0\n2,Other,-1\n",
			wantSubstr: "line 3:",
		},
		{
			name:       "malformed csv syntax",
			input:      "id,title,loan_days\n1,a\"b,0\n",
			wantSubstr: "line 2:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("got error %q, want substring %q", err.Error(), tc.wantSubstr)
			}
		})
	}
}
