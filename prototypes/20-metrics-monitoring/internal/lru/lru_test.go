package lru

import "testing"

func TestEvictionAndTTL(t *testing.T) {
	c := New[int](2, 10)
	c.Put("a", 1, 0)
	c.Put("b", 2, 0)
	c.Get("a", 1)
	c.Put("c", 3, 1) // evicts b, the least recently used
	if _, ok := c.Get("b", 2); ok {
		t.Fatal("b should be evicted")
	}
	if v, ok := c.Get("a", 2); !ok || v != 1 {
		t.Fatal("a should remain")
	}
	if _, ok := c.Get("a", 100); ok {
		t.Fatal("expired entry returned")
	}
}
