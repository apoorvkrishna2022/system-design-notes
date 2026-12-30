package ratelimit

import (
	"testing"
	"time"
)

func TestBurstThenRefill(t *testing.T) {
	now := time.Unix(0, 0)
	b := New(2, 1, now)
	if !b.Allow(now) || !b.Allow(now) || b.Allow(now) {
		t.Fatal("burst of 2 expected")
	}
	if !b.Allow(now.Add(time.Second)) || b.Allow(now.Add(time.Second)) {
		t.Fatal("one token per second expected")
	}
}
