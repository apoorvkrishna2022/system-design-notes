package main

import (
	"errors"
	"slices"
	"testing"
)

func TestSnapshotIsIsolated(t *testing.T) {
	c := live()
	s := c.Save("a")
	for range 2 { // restoring twice must give the same result
		c.Flags["timeout"] = "bad"
		c.Replicas[0] = "bad"
		c.Restore(s)
		if c.Flags["timeout"] != "2s" || c.Replicas[0] != "db-1" {
			t.Fatal(c)
		}
	}
}

func TestHistory(t *testing.T) {
	h := NewHistory(2)
	if _, err := h.Back(0); !errors.Is(err, ErrNoVersion) {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b", "c"} {
		h.Push(live().Save(n))
	}
	if !slices.Equal(h.Notes(), []string{"b", "c"}) {
		t.Fatal(h.Notes())
	}
	if _, err := h.Back(-1); err == nil {
		t.Fatal("negative must fail")
	}
}
