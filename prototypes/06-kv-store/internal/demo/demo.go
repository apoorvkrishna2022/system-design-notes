// Package demo is the narrated walk through the chapter.
package demo

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository"
	"prototypes/06-kv-store/internal/repository/lsm"
	"prototypes/06-kv-store/internal/service"
)

type narrator struct {
	w   io.Writer
	err error // first failure; Run returns it
}

func (n *narrator) say(format string, args ...any) { fmt.Fprintf(n.w, format+"\n", args...) }

func (n *narrator) check(err error) {
	if n.err == nil {
		n.err = err
	}
}

// cluster starts six nodes in three zones on real (temporary) storage.
func (n *narrator) cluster(q domain.Quorum) *service.Cluster {
	dir, err := os.MkdirTemp("", "quorumkv")
	n.check(err)
	c := service.NewCluster(repository.NewDurableStore(dir, lsm.Options{}), q)
	for i := range 6 {
		n.check(c.AddNode(fmt.Sprintf("n%d", i+1), fmt.Sprintf("dc%d", i%3+1)))
	}
	return c
}

func (n *narrator) put(c *service.Cluster, via, key, value string, ctx domain.VClock) domain.Result {
	r, err := c.Put(via, key, value, ctx)
	n.check(err)
	return r
}

func (n *narrator) get(c *service.Cluster, via, key string) domain.Result {
	r, err := c.Get(via, key)
	n.check(err)
	return r
}

// Run writes the demo to w.
func Run(w io.Writer) error {
	n := &narrator{w: w}
	for _, section := range []func(*narrator){
		storage, partitioning, quorum, conflicts, failures, antiEntropy, partition,
	} {
		section(n)
		if n.err != nil {
			break
		}
		n.say("")
	}
	return n.err
}

func storage(n *narrator) {
	n.say("== 1. One node: commit log -> memtable -> SSTable, Bloom filters ==")
	dir, err := os.MkdirTemp("", "lsm")
	n.check(err)
	defer os.RemoveAll(dir)

	// The same repository interface, two implementations, one crash.
	for _, s := range []struct {
		name  string
		store repository.Store
	}{{"map in memory", repository.MemoryStore{}}, {"commit log + LSM", repository.NewDurableStore(dir+"/repo", lsm.Options{})}} {
		repo, err := s.store.Open("n1")
		if err != nil {
			n.check(err)
			return
		}
		n.check(repo.Merge("k", []domain.Version{{Value: "v", Dot: domain.Dot{Node: "n1", N: 1}}}))
		repo.Close()
		repo, err = s.store.Open("n1")
		if err != nil {
			n.check(err)
			return
		}
		vs, err := repo.Load("k")
		n.check(err)
		repo.Close()
		n.say("%-17s after a crash the value is %q", s.name+":", domain.Values(vs))
	}

	opts := lsm.Options{MemtableBytes: 8 << 10, MaxTables: 8}
	db, err := lsm.Open(dir+"/engine", opts)
	if err != nil {
		n.check(err)
		return
	}
	for i := range 2000 {
		n.check(db.Put(fmt.Sprintf("user:%04d", i), []byte("some profile data")))
	}
	s := db.Stats()
	n.say("wrote 2000 keys: %d memtable flushes, %d SSTables, %d keys still only in memory", s.Flushes, s.SSTables, s.MemtableKeys)
	db.Close()
	db, err = lsm.Open(dir+"/engine", opts)
	if err != nil {
		n.check(err)
		return
	}
	defer db.Close()
	_, found, err := db.Get("user:1999")
	n.check(err)
	n.say("crash + restart: replayed %d records from the commit log; newest key present: %v", db.Stats().Replayed, found)
	for i := range 1000 {
		_, _, err := db.Get(fmt.Sprintf("user:%04d-missing", i))
		n.check(err)
	}
	s = db.Stats()
	n.say("1000 reads of absent keys: Bloom filters skipped %d table lookups, only %d touched disk", s.BloomSkips, s.TableReads)
	n.check(db.Compact())
	n.say("after compaction: %d SSTable", db.Stats().SSTables)
}

func partitioning(n *narrator) {
	n.say("== 2. Partitioning and replication (6 nodes, 3 datacenters, N=3) ==")
	c := n.cluster(domain.Quorum{N: 3, W: 2, R: 2})
	defer c.Close()
	for _, k := range []string{"cart:alice", "cart:bob", "session:42"} {
		home, _ := c.Replicas(k)
		var where []string
		for _, id := range home {
			where = append(where, id+"("+c.Zone(id)+")")
		}
		n.say("  %-11s -> %s", k, strings.Join(where, " "))
	}
}

func quorum(n *narrator) {
	n.say("== 3. Tunable N/W/R: write then immediately read, 500 times each (one replica is slow) ==")
	n.say("%-12s %-8s %-12s %-14s %s", "W, R (N=3)", "W+R>N", "stale reads", "write latency", "read latency")
	for _, q := range [][2]int{{1, 1}, {2, 1}, {2, 2}, {3, 1}, {1, 3}} {
		c := n.cluster(domain.Quorum{N: 3, W: q[0], R: q[1]})
		home, _ := c.Replicas("k")
		c.SetLatency(home[2], 20) // one overloaded replica
		stale, writeMs, readMs := 0, 0, 0
		var ctx domain.VClock
		for i := range 500 {
			want := fmt.Sprint("v", i)
			wr := n.put(c, "n1", "k", want, ctx)
			ctx = wr.Context
			rd := n.get(c, "n1", "k")
			if !slices.Contains(domain.Values(rd.Versions), want) {
				stale++
			}
			writeMs += wr.LatencyMs
			readMs += rd.LatencyMs
			n.check(c.Settle())
		}
		n.say("W=%d R=%d      %-8v %-12d %6.1f ms %12.1f ms", q[0], q[1], q[0]+q[1] > 3, stale, float64(writeMs)/500, float64(readMs)/500)
		c.Close()
	}
	n.say("Overlapping quorums give fresh reads; a larger quorum waits longer.")
}

func conflicts(n *narrator) {
	n.say("== 4. Vector clocks and conflicting writes ==")
	d1, d2 := domain.VClock{"Sx": 1}, domain.VClock{"Sx": 2}
	d3, d4 := domain.VClock{"Sx": 2, "Sy": 1}, domain.VClock{"Sx": 2, "Sz": 1}
	n.say("  D1 %v vs D2 %v: D1 is %v", d1, d2, d1.Compare(d2))
	n.say("  D3 %v vs D4 %v: %v", d3, d4, d3.Compare(d4))

	c := n.cluster(domain.Quorum{N: 3, W: 2, R: 2, Repair: true})
	defer c.Close()
	n.put(c, "n1", "cart", "milk", nil)
	n.check(c.Settle())
	// Two devices read the same cart, then both write.
	phone := n.get(c, "n1", "cart")
	laptop := n.get(c, "n4", "cart")
	n.put(c, "n1", "cart", "milk,eggs", phone.Context)
	n.put(c, "n4", "cart", "milk,beer", laptop.Context)
	n.check(c.Settle())
	got := n.get(c, "n2", "cart")
	n.say("phone and laptop both edit the cart they read at %v:", phone.Context)
	var items []string
	for _, v := range got.Versions {
		n.say("  sibling %-11q clock %v", v.Value, v.Clock())
		items = append(items, strings.Split(v.Value, ",")...)
	}
	if len(got.Versions) > 1 {
		n.say("keeping only one of them (\"last write wins\") would silently drop an item")
	}
	slices.Sort(items)
	n.put(c, "n2", "cart", strings.Join(slices.Compact(items), ","), got.Context)
	n.check(c.Settle())
	got = n.get(c, "n3", "cart")
	n.say("the application merges and writes back with the context: %q, %d version", domain.Values(got.Versions), len(got.Versions))
}

func hintCount(n *narrator, c *service.Cluster) (total int) {
	status, err := c.Status()
	n.check(err)
	for _, s := range status {
		total += s.Hints
	}
	return total
}

func failures(n *narrator) {
	n.say("== 5. Temporary failure: gossip, sloppy quorum, hinted handoff ==")
	c := n.cluster(domain.Quorum{N: 3, W: 3, R: 1, Sloppy: true})
	defer c.Close()
	for range 5 {
		n.check(c.Tick())
	}
	home, _ := c.Replicas("order:7")
	observer, dead := home[0], home[1]
	n.say("order:7 lives on %v; killing %s", home, dead)
	n.check(c.Kill(dead))
	res := n.put(c, observer, "order:7", "paid", nil)
	n.say("write before gossip notices: stand-in %v, latency %d ms (waited for a timeout)", res.Hinted, res.LatencyMs)
	rounds := 0
	for !slices.Contains(c.Suspects(observer), dead) && rounds < 50 {
		n.check(c.Tick())
		rounds++
	}
	n.say("after %d more gossip rounds %s suspects %v", rounds, observer, c.Suspects(observer))
	res = n.put(c, observer, "order:7", "shipped", res.Context)
	n.say("write after detection: latency %d ms, stand-in %v", res.LatencyMs, res.Hinted)
	n.check(c.Settle())
	held := hintCount(n, c)
	n.check(c.Revive(dead))
	n.check(c.Tick())
	vs, err := c.Peek(dead, "order:7")
	n.check(err)
	n.say("%s returns: hints held before %d, after handoff %d; it now stores %q", dead, held, hintCount(n, c), domain.Values(vs))
}

func keysOn(n *narrator, c *service.Cluster, id string) int {
	status, err := c.Status()
	n.check(err)
	for _, s := range status {
		if s.ID == id {
			return s.Keys
		}
	}
	return 0
}

func antiEntropy(n *narrator) {
	n.say("== 6. Permanent failure: Merkle-tree anti-entropy ==")
	q := domain.Quorum{N: 3, W: 3, R: 1}
	c := n.cluster(q)
	defer c.Close()
	for i := range 600 {
		n.put(c, "n1", fmt.Sprint("item:", i), "x", nil)
	}
	sync := func() domain.SyncStats {
		st, err := c.AntiEntropy()
		n.check(err)
		return st
	}
	st := sync()
	n.say("replicas already equal: compared %d hashes, sent %d keys (%d key pairs covered)", st.HashesCompared, st.KeysSent, st.KeysShared)
	q.W = 2
	c.SetQuorum(q)
	for i := range 5 { // one replica silently misses a write
		key := fmt.Sprint("item:", i)
		home, _ := c.Replicas(key)
		n.check(c.Kill(home[2]))
		n.put(c, home[0], key, "updated", n.get(c, home[0], key).Context)
		n.check(c.Settle())
		n.check(c.Revive(home[2]))
	}
	st = sync()
	n.say("5 keys out of date:     compared %d hashes, sent %d keys (a full copy would ship %d)", st.HashesCompared, st.KeysSent, st.KeysShared)
	n.check(c.Wipe("n2"))
	st = sync()
	n.say("n2 disk replaced:       sent %d keys, n2 is back to %d replicas", st.KeysSent, keysOn(n, c, "n2"))
	n.check(c.AddNode("n7", "dc1"))
	sync()
	n.say("n7 joins (scale out):   it receives %d of the 600 keys", keysOn(n, c, "n7"))
}

func partition(n *narrator) {
	n.say("== 7. CAP: a network partition, strict quorum vs sloppy quorum ==")
	for _, sloppy := range []bool{false, true} {
		q := domain.Quorum{N: 3, W: 2, R: 2, Sloppy: sloppy, Repair: true}
		c := n.cluster(q)
		key := "seat:12A"
		n.put(c, "n1", key, "free", nil)
		n.check(c.Settle())
		home, fallback := c.Replicas(key)
		// One home replica is cut off together with one non-home node.
		n.check(c.Partition(home[0], fallback[0]))
		ctx := n.get(c, home[1], key).Context
		_, errMinority := c.Put(home[0], key, "sold to Ann", ctx)
		_, errMajority := c.Put(home[1], key, "sold to Bo", ctx)
		name := "strict (CP-leaning)"
		if sloppy {
			name = "sloppy (AP-leaning)"
		}
		n.say("%s: write on minority side ok=%v, on majority side ok=%v", name, errMinority == nil, errMajority == nil)
		n.check(c.Partition())
		for range 3 {
			n.check(c.Tick())
		}
		q.R = 3
		c.SetQuorum(q)
		n.say("   after healing: %q", domain.Values(n.get(c, home[1], key).Versions))
		c.Close()
	}
	n.say("Strict refused the minority write. Sloppy accepted both and the seat is sold twice:")
	n.say("siblings are fine for a shopping cart and wrong for a booking system.")
}
