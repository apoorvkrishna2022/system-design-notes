package lru

import (
	"testing"
	"time"
)

func TestEvictionAndTTL(t *testing.T) {
	now := time.Unix(0, 0)
	c := New(2, func() time.Time { return now })
	c.Put("a", "1", time.Minute)
	c.Put("b", "2", time.Minute)
	c.Get("a")
	c.Put("c", "3", time.Minute)
	if _, ok := c.Get("b"); ok {
		t.Fatal("b was least recently used and should be gone")
	}
	now = now.Add(2 * time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expired entry returned")
	}
}
