package ratelimit

import (
	"testing"
	"time"
)

func TestBurstThenRefill(t *testing.T) {
	now := time.Unix(0, 0)
	r := NewRateLimiter(1, 2, func() time.Time { return now })
	if !r.Allow("u") || !r.Allow("u") || r.Allow("u") {
		t.Fatal("burst of 2 expected")
	}
	now = now.Add(time.Second)
	if !r.Allow("u") || r.Allow("u") {
		t.Fatal("exactly one token after 1s")
	}
}
