package main

import (
	"errors"
	"testing"
	"time"
)

func TestFencing(t *testing.T) {
	now := time.Unix(0, 0)
	l := &LockService{now: func() time.Time { return now }}
	s := &Storage{}
	a, _ := l.Acquire(time.Second)
	if _, err := l.Acquire(time.Second); !errors.Is(err, ErrHeld) {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	b, _ := l.Acquire(time.Second)
	if b <= a {
		t.Fatal("token must increase")
	}
	l.Release(a)
	if _, err := l.Acquire(time.Second); !errors.Is(err, ErrHeld) {
		t.Fatal("stale release freed the lock")
	}
	if s.Write(b, "b") != nil || !errors.Is(s.Write(a, "a"), ErrStale) || s.Value != "b" {
		t.Fatal(s.Value)
	}
	l.Release(b)
	if _, err := l.Acquire(time.Second); err != nil {
		t.Fatal(err)
	}
}
