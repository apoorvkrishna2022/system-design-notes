package main

import (
	"errors"
	"testing"
)

func TestCommitIsAllOrNothing(t *testing.T) {
	for crash := 1; crash < 3; crash++ {
		s := newShop()
		s.FailAfter = crash
		u := NewUnitOfWork(s)
		if err := pay(u); err != nil {
			t.Fatal(err)
		}
		if _, err := u.Commit(); !errors.Is(err, ErrCrash) {
			t.Fatal(err)
		}
		if got, want := state(s), state(newShop()); got != want {
			t.Fatalf("partial write: %s", got)
		}
	}
}

func TestStaleCommitRejected(t *testing.T) {
	s := newShop()
	a, b := NewUnitOfWork(s), NewUnitOfWork(s)
	pay(a)
	pay(b)
	if _, err := a.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Commit(); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
}

func TestTracking(t *testing.T) {
	s := newShop()
	u := NewUnitOfWork(s)
	u.Get("wallet:ada") // read only: must not be written
	u.Insert("tmp", 1)
	u.Delete("tmp") // new then deleted: must not be written
	u.Delete("stock:book")
	if _, err := u.Get("stock:book"); !errors.Is(err, ErrMissing) {
		t.Fatal("deleted row still visible")
	}
	if n, err := u.Commit(); n != 1 || err != nil {
		t.Fatal(n, err)
	}
}

func TestDeleteThenInsert(t *testing.T) {
	s := newShop()
	u := NewUnitOfWork(s)
	u.Delete("stock:book")
	u.Insert("stock:book", 9)
	if _, err := u.Commit(); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Get("stock:book"); r.Value != 9 {
		t.Fatal(r)
	}
}
