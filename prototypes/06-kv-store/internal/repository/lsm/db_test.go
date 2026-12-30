package lsm

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func open(t *testing.T, dir string) *DB {
	t.Helper()
	db, err := Open(dir, Options{MemtableBytes: 512, MaxTables: 3})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestAgainstMapAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	db := open(t, dir)
	model := map[string]string{}
	for i := range 2000 {
		k := fmt.Sprintf("k%03d", (i*37)%300)
		if i%7 == 0 {
			delete(model, k)
			if err := db.Delete(k); err != nil {
				t.Fatal(err)
			}
		} else {
			model[k] = fmt.Sprint(i)
			if err := db.Put(k, []byte(model[k])); err != nil {
				t.Fatal(err)
			}
		}
		if i%500 == 499 {
			db.Close() // crash
			db = open(t, dir)
		}
	}
	check := func() {
		for i := range 300 {
			k := fmt.Sprintf("k%03d", i)
			v, ok, err := db.Get(k)
			want, exists := model[k]
			if err != nil || ok != exists || (ok && string(v) != want) {
				t.Fatalf("%s: got %q %v want %q %v (%v)", k, v, ok, want, exists, err)
			}
		}
		all, err := db.Scan("k")
		if err != nil || len(all) != len(model) {
			t.Fatalf("scan %d want %d (%v)", len(all), len(model), err)
		}
		part, _ := db.Scan("k01")
		for k := range part {
			if k[:3] != "k01" {
				t.Fatal("scan leaked", k)
			}
		}
	}
	check()
	if s := db.Stats(); s.SSTables == 0 {
		t.Fatal("expected flushes", s)
	}
	if err := db.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := db.Compact(); err != nil || db.Stats().SSTables != 1 {
		t.Fatal(err)
	}
	check()
}

func TestTornLogTailIsDiscarded(t *testing.T) {
	dir := t.TempDir()
	db := open(t, dir)
	db.Put("a", []byte("1"))
	db.Close()
	f, _ := os.OpenFile(filepath.Join(dir, "commit.log"), os.O_APPEND|os.O_WRONLY, 0)
	f.Write([]byte{1, 2, 3, 4, 40, 0, 0, 0, 9}) // half a record
	f.Close()
	db = open(t, dir)
	db.Put("b", []byte("2"))
	db.Close()
	db = open(t, dir)
	if db.Stats().Replayed != 2 {
		t.Fatal("replayed", db.Stats().Replayed)
	}
}

func TestConcurrentAccess(t *testing.T) {
	db := open(t, t.TempDir())
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				k := fmt.Sprintf("g%d-%03d", g, i)
				if err := db.Put(k, []byte(k)); err != nil {
					t.Error(err)
				}
				if v, ok, err := db.Get(k); !ok || err != nil || string(v) != k {
					t.Errorf("lost %s", k)
					return
				}
			}
		}()
	}
	wg.Wait()
}
