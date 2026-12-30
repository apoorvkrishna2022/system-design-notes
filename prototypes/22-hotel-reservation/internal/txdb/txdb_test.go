package txdb

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestDeadlockDetected(t *testing.T) {
	db := New()
	a, b := db.Begin(), db.Begin()
	a.Put("1", 1)
	b.Put("2", 1)
	done := make(chan error)
	go func() { done <- a.Put("2", 2) }()
	for {
		if waits, _ := db.Locks.Stats(); waits == 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err := b.Put("1", 2); !errors.Is(err, ErrDeadlock) {
		t.Fatal(err)
	}
	b.Rollback()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	a.Rollback()
}

func TestUniqueKeyAndRollback(t *testing.T) {
	db := New()
	a := db.Begin()
	a.Insert("k", 1)
	a.Rollback()
	b := db.Begin()
	if err := b.Insert("k", 2); err != nil {
		t.Fatal(err)
	}
	b.Commit()
	c := db.Begin()
	defer c.Rollback()
	if err := c.Insert("k", 3); !errors.Is(err, ErrDuplicateKey) {
		t.Fatal(err)
	}
}

func TestWALRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w")
	db, _, err := Open(path, false)
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	tx.Put("k", 7)
	tx.Commit()
	tx = db.Begin()
	tx.Put("lost", 1) // never committed
	if err := db.CrashMidAppend(); err != nil {
		t.Fatal(err)
	}
	for i := range 2 { // the second open proves the tail was truncated cleanly
		db2, n, err := Open(path, false)
		if err != nil || n != 1+i {
			t.Fatal(n, err)
		}
		var v int
		r := db2.Begin()
		if !r.Get("k", &v) || v != 7 || r.Get("lost", &v) {
			t.Fatal("wrong recovered state")
		}
		if i == 0 {
			r.Put("k2", 1)
			r.Commit()
		}
		db2.Close()
	}
}
