package lru

import (
	"testing"
	"time"
)

func TestEvictsOldestAndExpires(t *testing.T) {
	now := time.Unix(0, 0)
	c := NewLRU(2, time.Minute, func() time.Time { return now })
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Put("c", 3) // b is now least recently used
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	now = now.Add(2 * time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatal("a should have expired")
	}
}
