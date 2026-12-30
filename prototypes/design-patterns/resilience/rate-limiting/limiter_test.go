package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTokenBucket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewTokenBucket(10, 5)
		if got := burst(l, "a", 20); got != 5 {
			t.Fatalf("burst=%d", got)
		}
		time.Sleep(300 * time.Millisecond)
		if got := burst(l, "a", 20); got != 3 {
			t.Fatalf("refill=%d", got)
		}
		time.Sleep(time.Hour)
		if got := burst(l, "a", 20); got != 5 {
			t.Fatalf("cap=%d", got)
		}
		if burst(l, "b", 1) != 1 {
			t.Fatal("clients must be independent")
		}
	})
}

func TestFixedWindowBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewFixedWindow(5, time.Second)
		sleepToBoundary(time.Second, time.Millisecond)
		a := burst(l, "a", 20)
		time.Sleep(2 * time.Millisecond)
		if b := burst(l, "a", 20); a+b != 10 {
			t.Fatalf("a=%d b=%d", a, b)
		}
	})
}
