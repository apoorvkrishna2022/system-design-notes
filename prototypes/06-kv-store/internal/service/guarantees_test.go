package service

import (
	"slices"
	"testing"
)

func TestReadRepairFixesAStaleReplica(t *testing.T) {
	q := strict
	q.R = 3
	c := newCluster(t, q, nil)
	home, _ := c.Replicas("k")
	ok(t, c.Kill(home[2]))
	put(t, c, home[0], "k", "v", nil)
	ok(t, c.Settle())
	ok(t, c.Revive(home[2]))
	if vs, err := c.Peek(home[2], "k"); err != nil || len(vs) != 0 {
		t.Fatal("replica should be stale:", vs, err)
	}
	get(t, c, home[0], "k")
	if vs, err := c.Peek(home[2], "k"); err != nil || len(vs) != 1 {
		t.Fatal("read did not repair it:", vs, err)
	}
}

// A wiped node has forgotten its write counter. If it reused its old name, a
// new write would get an old dot and be mistaken for the old write.
func TestWipedNodeDoesNotReissueDots(t *testing.T) {
	c := newCluster(t, strict, nil)
	home, _ := c.Replicas("k")
	put(t, c, home[0], "k", "before", nil)
	ok(t, c.Settle())
	ok(t, c.Wipe(home[0]))
	put(t, c, home[0], "k", "after", nil)
	ok(t, c.Settle())
	_, err := c.AntiEntropy()
	ok(t, err)
	if got := vals(get(t, c, home[1], "k")); !slices.Equal(got, []string{"after", "before"}) {
		t.Fatal("a blind write was lost:", got)
	}
}
