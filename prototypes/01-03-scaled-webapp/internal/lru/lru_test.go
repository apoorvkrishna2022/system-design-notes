package lru

import (
	"testing"
	"time"
)

func TestCacheLRUAndTTL(t *testing.T) {
	now := time.Unix(0, 0)
	c := New[int](2, time.Second)
	c.now = func() time.Time { return now }
	c.Set("a", 1)
	c.Set("b", 2)
	c.Get("a") // a is now most recent, so b is the victim
	c.Set("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Error("b should have been evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("a should have survived")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.Get("a"); ok {
		t.Error("a should have expired")
	}
}

func TestCacheDeleteDuringLoadIsNotCached(t *testing.T) {
	c := New[string](2, time.Minute)
	c.GetOrLoad("k", func() string { c.Delete("k"); return "old" })
	if _, ok := c.Get("k"); ok {
		t.Fatal("stale value was cached after an invalidation")
	}
}
