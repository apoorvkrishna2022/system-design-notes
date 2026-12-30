package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository"
	"prototypes/06-kv-store/internal/repository/lsm"
)

var strict = domain.Quorum{N: 3, W: 2, R: 2, Repair: true}

func newCluster(t *testing.T, q domain.Quorum, store repository.Store) *Cluster {
	t.Helper()
	if store == nil {
		store = repository.NewDurableStore(t.TempDir(), lsm.Options{MemtableBytes: 4 << 10})
	}
	c := NewCluster(store, q)
	for i := range 6 {
		ok(t, c.AddNode(fmt.Sprintf("n%d", i+1), fmt.Sprintf("dc%d", i%3+1)))
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, c *Cluster, via, key, val string, ctx domain.VClock) domain.Result {
	t.Helper()
	r, err := c.Put(via, key, val, ctx)
	ok(t, err)
	return r
}

func get(t *testing.T, c *Cluster, via, key string) domain.Result {
	t.Helper()
	r, err := c.Get(via, key)
	ok(t, err)
	return r
}

func vals(r domain.Result) []string {
	v := domain.Values(r.Versions)
	slices.Sort(v)
	return v
}

// The central guarantee: with W+R>N a read sees the last acknowledged write,
// even though one replica per write is left behind.
func TestOverlappingQuorumReadsLatestWrite(t *testing.T) {
	for _, q := range []domain.Quorum{{N: 3, W: 2, R: 2}, {N: 3, W: 3, R: 1}, {N: 3, W: 1, R: 3}} {
		c := newCluster(t, q, nil)
		var ctx domain.VClock
		for i := range 200 {
			want := fmt.Sprint("v", i)
			ctx = put(t, c, "n1", "k", want, ctx).Context
			if got := vals(get(t, c, "n2", "k")); !slices.Equal(got, []string{want}) {
				t.Fatalf("%+v: got %v want %s", q, got, want)
			}
			ok(t, c.Settle())
		}
	}
}

func TestConcurrentWritersBecomeSiblings(t *testing.T) {
	c := newCluster(t, strict, nil)
	ctx := put(t, c, "n1", "cart", "a", nil).Context
	var wg sync.WaitGroup
	for i := range 10 { // all write after reading the same version
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Put("", "cart", fmt.Sprint("w", i), ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	ok(t, c.Settle())
	r := get(t, c, "n3", "cart")
	if len(r.Versions) != 10 {
		t.Fatal("writes were lost:", vals(r))
	}
	put(t, c, "n4", "cart", "merged", r.Context)
	ok(t, c.Settle())
	if got := vals(get(t, c, "n5", "cart")); !slices.Equal(got, []string{"merged"}) {
		t.Fatal(got)
	}
}

func TestDeleteDoesNotResurrect(t *testing.T) {
	c := newCluster(t, strict, nil)
	ctx := put(t, c, "n1", "k", "v", nil).Context
	ok(t, c.Settle())
	home, _ := c.Replicas("k")
	ok(t, c.Kill(home[2])) // misses the delete
	_, err := c.Delete(home[0], "k", ctx)
	ok(t, err)
	ok(t, c.Revive(home[2]))
	_, err = c.AntiEntropy()
	ok(t, err)
	for _, id := range home {
		vs, err := c.Peek(id, "k")
		ok(t, err)
		if len(domain.Values(vs)) != 0 {
			t.Fatal("deleted value came back on", id)
		}
	}
}

func TestStrictQuorumRejectsButSloppyAcceptsAndHandsOff(t *testing.T) {
	q := domain.Quorum{N: 3, W: 3, R: 1}
	c := newCluster(t, q, nil)
	home, _ := c.Replicas("k")
	ok(t, c.Kill(home[1]))
	if _, err := c.Put(home[0], "k", "v", nil); !errors.Is(err, domain.ErrQuorum) {
		t.Fatal("strict W=3 with a dead replica must fail:", err)
	}
	if vs, _ := c.Peek(home[0], "k"); len(vs) != 0 {
		t.Fatal("rejected write must not be applied")
	}
	q.Sloppy = true
	c.SetQuorum(q)
	res := put(t, c, home[0], "k", "v", nil)
	if len(res.Hinted) != 1 || res.LatencyMs < timeoutMs {
		t.Fatal(res)
	}
	ok(t, c.Revive(home[1]))
	ok(t, c.Tick())
	vs, err := c.Peek(home[1], "k")
	ok(t, err)
	st, err := c.Status()
	ok(t, err)
	hints := 0
	for _, s := range st {
		hints += s.Hints
	}
	if !slices.Equal(domain.Values(vs), []string{"v"}) || hints != 0 {
		t.Fatal("handoff failed", vs, hints)
	}
}

func TestGossipDetectsDeathAndRecoveryWithoutFalsePositives(t *testing.T) {
	c := newCluster(t, strict, nil)
	for range 300 {
		ok(t, c.Tick())
		for i := range 6 {
			if s := c.Suspects(fmt.Sprintf("n%d", i+1)); len(s) != 0 {
				t.Fatal("false positive", s)
			}
		}
	}
	ok(t, c.Kill("n3"))
	for range 3 * failAfter {
		ok(t, c.Tick())
	}
	if !slices.Equal(c.Suspects("n1"), []string{"n3"}) {
		t.Fatal(c.Suspects("n1"))
	}
	ok(t, c.Revive("n3"))
	for range 3 * failAfter {
		ok(t, c.Tick())
	}
	if len(c.Suspects("n1")) != 0 {
		t.Fatal("recovery not noticed")
	}
}

func TestPartition(t *testing.T) {
	c := newCluster(t, strict, nil)
	home, fallback := c.Replicas("seat")
	ok(t, c.Partition(home[0], fallback[0]))
	if _, err := c.Put(home[0], "seat", "a", nil); !errors.Is(err, domain.ErrQuorum) {
		t.Fatal("minority must be rejected", err)
	}
	q := strict
	q.Sloppy = true
	c.SetQuorum(q)
	put(t, c, home[0], "seat", "a", nil)
	put(t, c, home[1], "seat", "b", nil)
	ok(t, c.Partition())
	ok(t, c.Tick())
	q.R = 3
	c.SetQuorum(q)
	if got := vals(get(t, c, home[1], "seat")); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatal(got)
	}
}

func TestAntiEntropyRestoresWipedNodeAndNewNode(t *testing.T) {
	for _, store := range []repository.Store{nil, repository.MemoryStore{}} {
		c := newCluster(t, domain.Quorum{N: 3, W: 3, R: 1}, store)
		for i := range 200 {
			put(t, c, "n1", fmt.Sprint("k", i), strings.Repeat("x", 20), nil)
		}
		before, err := c.Status()
		ok(t, err)
		ok(t, c.Wipe("n2"))
		st, err := c.AntiEntropy()
		ok(t, err)
		after, err := c.Status()
		ok(t, err)
		if after[1].Keys != before[1].Keys || st.KeysSent != before[1].Keys {
			t.Fatal("not restored", before[1].Keys, after[1].Keys, st)
		}
		st, err = c.AntiEntropy()
		ok(t, err)
		if st.KeysSent != 0 {
			t.Fatal("must converge", st)
		}
		ok(t, c.AddNode("n7", "dc1"))
		_, err = c.AntiEntropy()
		ok(t, err)
		after, err = c.Status()
		ok(t, err)
		if after[6].Keys == 0 {
			t.Fatal("new node got nothing")
		}
	}
}

// A wiped coordinator must not reuse old dots, or new writes look obsolete.
func TestWritesAfterWipeAreNotSwallowed(t *testing.T) {
	c := newCluster(t, strict, nil)
	ctx := put(t, c, "n1", "k", "old", nil).Context
	ok(t, c.Settle())
	home, _ := c.Replicas("k")
	ok(t, c.Wipe(home[0]))
	put(t, c, home[0], "k", "new", ctx)
	ok(t, c.Settle())
	if got := vals(get(t, c, home[1], "k")); !slices.Equal(got, []string{"new"}) {
		t.Fatal(got)
	}
}
