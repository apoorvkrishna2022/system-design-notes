package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestLRUAndTTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache(2, time.Minute)
		c.Set("a", "1")
		c.Set("b", "2")
		c.Get("a") // b is now least recently used
		c.Set("c", "3")
		if _, ok := c.Get("b"); ok {
			t.Fatal("b should be evicted")
		}
		if v, _ := c.Get("a"); v != "1" {
			t.Fatal("a lost")
		}
		time.Sleep(2 * time.Minute)
		if _, ok := c.Get("a"); ok {
			t.Fatal("a should have expired")
		}
	})
}

func TestCacheAside(t *testing.T) {
	p := newShop()
	p.Get("p1")
	p.Get("p1")
	if p.db.Reads != 1 {
		t.Fatal(p.db.Reads)
	}
	p.Update("p1", "$12")
	if p.Get("p1") != "$12" {
		t.Fatal("stale after update")
	}
}

func TestKnownRace(t *testing.T) {
	p := newShop()
	race(p)
	if p.Get("p1") != "$10" {
		t.Fatal("expected the documented stale value")
	}
}

// Update must remove the entry, not write it: with two concurrent writers, a
// late cache write could otherwise install the older value.
func TestUpdateInvalidates(t *testing.T) {
	p := newShop()
	p.Get("p1")
	p.Update("p1", "$12")
	if v, ok := p.cache.Get("p1"); ok {
		t.Fatal("still cached after update:", v)
	}
}
