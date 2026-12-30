package lsm

import (
	"fmt"
	"testing"
)

func TestOverwriteDeleteCompactReopen(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(dir, 50)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 600 {
		db.Write(KV{fmt.Sprintf("k%03d", i%200), fmt.Appendf(nil, "v%d", i)})
	}
	db.Write(KV{"k007", nil}, KV{"k008", []byte{}})
	check := func() {
		if _, ok := db.Get("k007"); ok {
			t.Fatal("deleted key visible")
		}
		if v, ok := db.Get("k005"); !ok || string(v) != "v405" && string(v) != "v5" && string(v) != "v205" {
			t.Fatal("missing", string(v), ok)
		}
		if v, ok := db.Get("k005"); !ok || string(v) != "v405" {
			t.Fatalf("latest value = %q", v)
		}
		if v, ok := db.Get("k008"); !ok || len(v) != 0 {
			t.Fatal("empty value is not a deletion")
		}
		if n := len(db.Scan("k")); n != 199 {
			t.Fatal("scan", n)
		}
	}
	check()
	if db.Stats().Compactions == 0 {
		t.Fatal("expected a compaction")
	}
	db.wal.Write([]byte{0, 0, 0, 9, 1, 2}) // torn write
	db.Close()
	if db, err = Open(dir, 50); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	check()
}

func TestBloomNeverForgets(t *testing.T) {
	b := newBloom(1000)
	for i := range 1000 {
		b.add(fmt.Sprint("in", i))
	}
	false_ := 0
	for i := range 1000 {
		if !b.mayContain(fmt.Sprint("in", i)) {
			t.Fatal("false negative")
		}
		if b.mayContain(fmt.Sprint("out", i)) {
			false_++
		}
	}
	if false_ > 50 {
		t.Fatal("too many false positives", false_)
	}
}
