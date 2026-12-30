package repository

import (
	"testing"
	"time"
)

func TestLRU(t *testing.T) {
	now := time.Unix(0, 0)
	c := NewLRU(2, time.Second, func() time.Time { return now })
	c.Put("a", "1")
	c.Put("b", "2")
	c.Get("a")
	c.Put("c", "3") // evicts b, the least recently used
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != "1" {
		t.Fatal("a should survive")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.Get("a"); ok || c.Len() != 1 {
		t.Fatal("a should have expired")
	}
}
