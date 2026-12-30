package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestTailResumesAndSkipsTornRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal")
	db, err := OpenProductRepository(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	idx := NewSearchIndex()
	db.Save(Change{"1", "a"})
	idx.Tail(path)
	db.Save(Change{"2", "b"})
	db.Save(Change{"1", ""})
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	defer f.Close()
	f.WriteString(`{"ID":"3",`)
	if n, err := idx.Tail(path); n != 2 || err != nil || !maps.Equal(idx.Docs, db.rows) {
		t.Fatal(n, err, idx.Docs)
	}
	f.WriteString("\"Name\":\"c\"}\n")
	if n, err := idx.Tail(path); n != 1 || err != nil || idx.Docs["3"] != "c" {
		t.Fatal(n, err, idx.Docs)
	}
}
