package repository

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
)

func TestBothTrieDBsRoundTrip(t *testing.T) {
	in := []domain.Suggestion{{Query: "tea", Score: 2.5}, {Query: "ten", Score: 7}, {Query: "to do", Score: 1}}
	dir := t.TempDir()
	for _, db := range []TrieDB{TrieFile(filepath.Join(dir, "t")), PrefixTable(filepath.Join(dir, "p"))} {
		if _, err := db.Save(in); err != nil {
			t.Fatal(err)
		}
		out, err := db.Load()
		if err != nil || !slices.Equal(in, out) {
			t.Fatal(out, err)
		}
	}
}

func TestLogReplaysInOrder(t *testing.T) {
	l, err := OpenFileLog(filepath.Join(t.TempDir(), "q.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	for _, q := range []string{"a b", "c"} {
		l.Append(domain.LogEntry{At: time.Unix(5, 0), Weight: 10, Query: q})
	}
	var got []string
	if err := l.Scan(func(e domain.LogEntry) { got = append(got, e.Query) }); err != nil || !slices.Equal(got, []string{"a b", "c"}) {
		t.Fatal(got, err)
	}
}
