package main

import (
	"errors"
	"testing"
)

func TestSession(t *testing.T) {
	db := newDB()
	s := NewSession(db)
	a, _ := s.Get("c1")
	b, _ := s.Get("c1")
	if a != b || db.Reads != 1 {
		t.Fatal("not identical or re-read")
	}
	changeCity(a)
	changePhone(b)
	s.Flush()
	if got := db.rows["c1"]; got.City != "Delhi" || got.Phone != "999" {
		t.Fatal(got)
	}
	if _, err := s.Get("zz"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
