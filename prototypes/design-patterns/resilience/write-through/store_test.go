package main

import (
	"errors"
	"testing"
)

func TestCacheMatchesDB(t *testing.T) {
	db := &memDB{rows: map[string]string{}}
	w := New(db)
	if err := w.Put("k", "1"); err != nil {
		t.Fatal(err)
	}
	if v, _ := w.Get("k"); v != "1" || db.reads != 0 {
		t.Fatal("read after write should hit the cache")
	}
	db.fail = true
	if w.Put("k", "2") == nil {
		t.Fatal("want error")
	}
	if v, _ := w.Get("k"); v != "1" || v != db.rows["k"] {
		t.Fatal("cache diverged")
	}
}

// lostReply applies the write and then reports failure, like a network timeout.
type lostReply struct{ *memDB }

func (d lostReply) Save(k, v string) error {
	if err := d.memDB.Save(k, v); err != nil {
		return err
	}
	return errors.New("reply lost")
}

func TestUnknownWriteOutcomeDropsCachedValue(t *testing.T) {
	db := &memDB{rows: map[string]string{}}
	w := New(db)
	_ = w.Put("k", "1")
	w.db = lostReply{db}
	if w.Put("k", "2") == nil {
		t.Fatal("want error")
	}
	if v, _ := w.Get("k"); v != "2" {
		t.Fatal("cache kept a value the database no longer has:", v)
	}
}
