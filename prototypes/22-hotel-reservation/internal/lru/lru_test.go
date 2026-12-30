package lru

import (
	"testing"
	"time"
)

func TestEvictionAndTTL(t *testing.T) {
	now := time.Unix(0, 0)
	c := New(2, time.Second)
	c.now = func() time.Time { return now }
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Put("c", 3) // evicts b
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatal("a should survive")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.Get("a"); ok {
		t.Fatal("a should expire")
	}
}
