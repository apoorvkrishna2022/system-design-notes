package service

import (
	"math"

	"prototypes/05-consistent-hashing/internal/countmin"
	"prototypes/05-consistent-hashing/internal/domain"
	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
)

// Consistent hashing balances KEYS, not REQUESTS. If one key (a celebrity's
// profile) receives 20% of all traffic, its owner is overloaded no matter how
// many virtual nodes you use. Two fixes are implemented here.

// Strategy picks a node for one request.
type Strategy func(key string) string

// Plain always uses the owner on the ring.
func Plain(r *hashring.Ring) Strategy { return r.Lookup }

// ReplicateHot spreads keys that exceed hotShare of all traffic over the next
// `copies` nodes on the ring, round-robin. The price: several copies to fill
// and to invalidate on writes.
func ReplicateHot(r *hashring.Ring, hotShare float64, copies int) Strategy {
	sketch := countmin.New(2048)
	turn := 0
	return func(key string) string {
		est := sketch.Add(key)
		if sketch.Total() > 1000 && float64(est) > hotShare*float64(sketch.Total()) {
			nodes := r.Successors(key, copies)
			turn++
			return nodes[turn%len(nodes)]
		}
		return r.Lookup(key)
	}
}

// BoundedLoad implements "consistent hashing with bounded loads": no node may
// hold more than factor x the average number of in-flight requests. If the
// owner is full, keep walking clockwise. "In flight" is modelled as the last
// `window` requests.
func BoundedLoad(r *hashring.Ring, factor float64, window int) Strategy {
	load := map[string]int{}
	recent := make([]string, window)
	n := 0
	return func(key string) string {
		if old := recent[n%window]; old != "" {
			load[old]-- // this request has finished
		}
		members := r.Nodes()
		inFlight := min(n+1, window)
		capacity := int(math.Ceil(factor * float64(inFlight) / float64(len(members))))
		chosen := ""
		for _, node := range r.Successors(key, len(members)) {
			if load[node] < capacity {
				chosen = node
				break
			}
		}
		load[chosen]++
		recent[n%window] = chosen
		n++
		return chosen
	}
}

// Simulate replays requests through a strategy with one cache per node.
func Simulate(nodes []string, pick Strategy, requests []string) domain.SimResult {
	load := map[string]int{}
	caches := map[string]repository.CacheRepository{}
	for _, n := range nodes {
		caches[n] = repository.NewLRUCache(2000)
	}
	hits := 0
	for _, key := range requests {
		n := pick(key)
		load[n]++
		if _, ok := caches[n].Get(key); ok {
			hits++
		} else {
			caches[n].Put(key, key)
		}
	}
	return domain.SimResult{Spread: SpreadOf(nodes, load), HitRate: float64(hits) / float64(len(requests))}
}
