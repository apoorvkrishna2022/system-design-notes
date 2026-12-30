package main

import (
	"errors"
	"testing"
)

func TestPlace(t *testing.T) {
	repo, mail := NewMemRepo(), NewOutbox()
	s := NewOrderService(repo, mail)
	if err := s.Place("1", "a", 5); err != nil || repo.rows["1"] != 5 || len(mail.sent) != 1 {
		t.Fatal(err)
	}
	repo.down = true
	if s.Place("2", "a", 5) == nil || len(mail.sent) != 1 {
		t.Fatal("mail sent for unsaved order")
	}
	if !errors.Is(s.Place("3", "a", 0), ErrAmount) {
		t.Fatal("amount")
	}
}

type a struct{}
type b struct{}

func TestContainer(t *testing.T) {
	c := NewContainer()
	var x *a
	if err := c.Resolve(&x); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
	c.Provide(func(*b) *a { return &a{} })
	c.Provide(func(*a) *b { return &b{} })
	if err := c.Resolve(&x); !errors.Is(err, ErrCycle) {
		t.Fatal(err)
	}
	c.Provide(func() *b { return &b{} })
	var y *a
	if c.Resolve(&x) != nil || c.Resolve(&y) != nil || x != y {
		t.Fatal("not built once")
	}
}
