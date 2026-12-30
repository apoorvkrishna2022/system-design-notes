// Package demo is the narrated walk through the chapter.
package demo

import (
	"fmt"
	"io"
	"strconv"

	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
	"prototypes/05-consistent-hashing/internal/service"
	"prototypes/05-consistent-hashing/internal/workload"
)

func nodeNames(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "cache-" + strconv.Itoa(i)
	}
	return out
}

func fill(r hashring.Router, nodes []string) hashring.Router {
	for _, n := range nodes {
		r.Add(n, 1)
	}
	return r
}

// Run writes the demo to w.
func Run(w io.Writer) {
	say := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	nodes := nodeNames(10)
	keys := workload.Keys(100_000)

	say("== 1. The rehashing problem: how many of %d keys move? ==", len(keys))
	say("%-22s %-14s %-14s", "strategy", "add 1 node", "lose 1 node")
	strategies := []struct {
		name string
		make func() hashring.Router
	}{
		{"hash % N", func() hashring.Router { return &hashring.Modulo{} }},
		{"ring, 200 vnodes", func() hashring.Router { return hashring.NewRing(200, nil) }},
		{"rendezvous", func() hashring.Router { return &hashring.Rendezvous{} }},
	}
	for _, s := range strategies {
		r := fill(s.make(), nodes)
		before := service.Assign(r, keys)
		r.Add("cache-10", 1)
		added := service.MovedFraction(before, service.Assign(r, keys))
		r.Remove("cache-10")
		r.Remove("cache-3")
		lost := service.MovedFraction(before, service.Assign(r, keys))
		say("%-22s %12.1f%% %12.1f%%", s.name, 100*added, 100*lost)
	}
	say("Ideal is 1/11 = 9.1%% when adding and 1/10 = 10%% when losing a node.\n")

	say("== 2. What that does to the database ==")
	for _, s := range []struct {
		name string
		r    hashring.Router
	}{{"hash % N", &hashring.Modulo{}}, {"ring", hashring.NewRing(200, nil)}} {
		db := repository.NewDatabase()
		c := service.NewCluster(s.r, 20_000, repository.NewLRUCache, db)
		for _, n := range nodes {
			c.AddNode(n, 1)
		}
		hot := keys[:50_000]
		for _, k := range hot {
			c.Get(k)
		}
		warm := db.Reads()
		c.KillNode("cache-3")
		for _, k := range hot {
			c.Get(k)
		}
		say("%-9s warm-up: %d DB reads; after cache-3 crashes, replaying the same keys costs %d DB reads",
			s.name, warm, db.Reads()-warm)
	}
	say("")

	say("== 3. Virtual nodes even out the load (10 nodes, %d keys) ==", len(keys))
	say("%-8s %-9s %-9s %-10s %-12s %s", "vnodes", "min keys", "max keys", "stddev", "biggest arc", "keys of a dead node go to")
	for _, v := range []int{1, 10, 100, 1000} {
		r := hashring.NewRing(v, nil)
		fill(r, nodes)
		a := service.Assign(r, keys)
		sp := service.SpreadOf(nodes, service.CountLoad(a))
		biggest := 0.0
		for _, share := range r.Ownership() {
			biggest = max(biggest, share)
		}
		r.Remove("cache-3")
		heirs := map[string]bool{}
		for k, n := range a {
			if n == "cache-3" {
				heirs[r.Lookup(k)] = true
			}
		}
		say("%-8d %-9.0f %-9.0f %8.1f%% %10.1f%%   %d node(s)", v, sp.Min, sp.Max, sp.StdDevPct, 100*biggest, len(heirs))
	}
	say("With 1 vnode a single neighbour inherits everything and can fall over next (cascade).\n")

	say("== 4. Weights: a machine with 3x the memory gets 3x the vnodes ==")
	r := hashring.NewRing(200, nil)
	r.Add("small-a", 1)
	r.Add("small-b", 1)
	r.Add("big", 3)
	load := service.CountLoad(service.Assign(r, keys))
	for _, n := range r.Nodes() {
		say("  %-8s %6d keys (%.1f%%)", n, load[n], 100*float64(load[n])/float64(len(keys)))
	}
	say("")

	say("== 5. A bad hash function ruins the ring ==")
	for _, h := range []struct {
		name string
		f    hashring.HashFunc
	}{{"sum of bytes", hashring.SumHash}, {"FNV-1a only", hashring.FNV1a}, {"FNV-1a + fmix32", hashring.Hash}} {
		r := hashring.NewRing(100, h.f)
		fill(r, nodes)
		sp := service.SpreadOf(nodes, service.CountLoad(service.Assign(r, keys)))
		say("  %-16s busiest node has %.2fx the average, stddev %.0f%%", h.name, sp.PeakToMean, sp.StdDevPct)
	}
	say("")

	say("== 6. Hotspots: balanced keys are not balanced traffic ==")
	reqs := workload.Zipf(keys[:20_000], 200_000, 1.1, 7)
	ring := hashring.NewRing(200, nil)
	fill(ring, nodes)
	say("Zipf traffic, %d requests over 20000 keys, 10 nodes", len(reqs))
	say("%-34s %-22s %s", "strategy", "busiest / average", "hit rate")
	for _, s := range []struct {
		name string
		pick service.Strategy
	}{
		{"plain ring", service.Plain(ring)},
		{"replicate keys above 1% traffic x5", service.ReplicateHot(ring, 0.01, 5)},
		{"bounded loads (factor 1.25)", service.BoundedLoad(ring, 1.25, 1000)},
	} {
		res := service.Simulate(nodes, s.pick, reqs)
		say("%-34s %-22.2f %.1f%%", s.name, res.Spread.PeakToMean, 100*res.HitRate)
	}
	say("\nBoth flatten the load. The price is extra copies of some keys: more cold misses, and every copy must be invalidated on a write.")
}
