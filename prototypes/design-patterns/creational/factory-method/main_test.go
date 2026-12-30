package main

import (
	"errors"
	"testing"
)

func TestDeliverRetriesWithFreshConnection(t *testing.T) {
	for _, mk := range []func(*wire) Channel{
		func(w *wire) Channel { return Email{w} },
		func(w *wire) Channel { return SMS{w} },
	} {
		w := &wire{failNext: 2}
		n, err := Deliver(mk(w), "x", "hello", 3)
		if err != nil || n != 3 || w.opened != 3 || w.closed != 3 || len(w.log) != 1 {
			t.Fatalf("n=%d err=%v wire=%+v", n, err, w)
		}
	}
}

func TestDeliverGivesUp(t *testing.T) {
	w := &wire{failNext: 10}
	if _, err := Deliver(SMS{w}, "x", "hello", 3); !errors.Is(err, errReset) {
		t.Fatal(err)
	}
}
