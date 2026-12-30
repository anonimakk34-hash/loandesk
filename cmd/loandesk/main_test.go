package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDeterministicAcrossWorkers(t *testing.T) {
	path := filepath.Join("..", "..", "books.csv")
	want := fmt.Sprintf(
		"Loaded 12 books from %s\n"+
			"Records 12\n"+
			"Sequential 7\n"+
			"Channel 7\n"+
			"Mutex 7\n"+
			"Every ID seen once: true\n"+
			"Cancelled run stopped\n"+
			"Members 3 tried 12 books each\n"+
			"Borrowed 7, rejected 29\n"+
			"Available after simulation 0\n"+
			"Available after returns 7\n",
		path,
	)

	var first string
	for _, w := range []int{1, 2, 8} {
		var buf bytes.Buffer
		if err := run(&buf, path, w, 3); err != nil {
			t.Fatalf("run(workers=%d) failed: %v", w, err)
		}
		got := buf.String()
		if got != want {
			t.Fatalf("workers=%d output mismatch:\n--- got ---\n%s--- want ---\n%s", w, got, want)
		}
		if first == "" {
			first = got
		} else if got != first {
			t.Fatalf("workers=%d output differed from workers=1", w)
		}
	}
}

func TestRunInvalidWorkers(t *testing.T) {
	var buf bytes.Buffer
	err := run(&buf, filepath.Join("..", "..", "books.csv"), 0, 3)
	if err == nil {
		t.Fatal("expected error for workers=0, got nil")
	}
	if !strings.Contains(err.Error(), "workers must be at least 1, got 0") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunDuplicateCSV(t *testing.T) {
	dupPath := filepath.Join(t.TempDir(), "dup.csv")
	content := strings.Join([]string{
		"id,title,loan_days",
		"7,First,30",
		"1,Second,0",
		"7,Dup,0",
	}, "\n")
	if err := os.WriteFile(dupPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp csv: %v", err)
	}

	var buf bytes.Buffer
	err := run(&buf, dupPath, 4, 3)
	if err == nil {
		t.Fatal("expected error for duplicate ID CSV, got nil")
	}
	want := "line 4: duplicate id 7 (first seen on line 2)"
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("got error %q, want substring %q", err.Error(), want)
	}
}
