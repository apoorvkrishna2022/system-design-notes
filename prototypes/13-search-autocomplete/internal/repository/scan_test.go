package repository

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
)

// Searches keep arriving while a rebuild scans the log. A line that is only
// half flushed must not be counted as a shorter query.
func TestScanIgnoresWritesThatArriveDuringIt(t *testing.T) {
	log, err := OpenFileLog(filepath.Join(t.TempDir(), "q.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	word := strings.Repeat("a", 45)
	add := func() {
		if err := log.Append(domain.LogEntry{At: time.Unix(1, 0), Weight: 1, Query: word}); err != nil {
			t.Fatal(err)
		}
	}
	add()
	first := true
	err = log.Scan(func(e domain.LogEntry) {
		if e.Query != word {
			t.Fatalf("saw a torn query %q", e.Query)
		}
		if first {
			first = false
			for range 100 { // more than one write buffer
				add()
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
