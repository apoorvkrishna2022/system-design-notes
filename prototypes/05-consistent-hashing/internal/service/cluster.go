// Package service holds the behaviour: a look-aside cache cluster, the hot-key
// routing strategies and the measurements the demo reports.
package service

import (
	"sync"

	"prototypes/05-consistent-hashing/internal/domain"
	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
)

// Cluster routes a key to a cache node, reads its cache, falls back to the
// database on a miss and fills the cache.
type Cluster struct {
	mu           sync.Mutex // routers are not goroutine safe on their own
	router       hashring.Router
	capacity     int
	newCache     func(capacity int) repository.CacheRepository
	caches       map[string]repository.CacheRepository
	db           repository.SourceRepository
	hits, misses int
}

// NewCluster wires a routing strategy to per-node caches and a database.
func NewCluster(r hashring.Router, capacityPerNode int,
	newCache func(int) repository.CacheRepository, db repository.SourceRepository) *Cluster {
	return &Cluster{router: r, capacity: capacityPerNode, newCache: newCache,
		caches: map[string]repository.CacheRepository{}, db: db}
}

// AddNode brings an empty (cold) cache node into service.
func (c *Cluster) AddNode(name string, weight int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.router.Add(name, weight)
	if c.caches[name] == nil {
		c.caches[name] = c.newCache(c.capacity * max(weight, 1))
	}
}

// KillNode simulates a crash: its cached data is gone and the router stops
// sending traffic to it.
func (c *Cluster) KillNode(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.router.Remove(name)
	delete(c.caches, name)
}

// Get serves a read and reports which node handled it and whether it hit.
func (c *Cluster) Get(key string) domain.Read {
	c.mu.Lock()
	defer c.mu.Unlock()
	res := domain.Read{Key: key, Node: c.router.Lookup(key), RingPosition: hashring.Hash(key)}
	cache := c.caches[res.Node]
	if cache == nil { // no nodes at all: the database takes everything
		c.misses++
		res.Value = c.db.Load(key)
		return res
	}
	if res.Value, res.Hit = cache.Get(key); res.Hit {
		c.hits++
		return res
	}
	c.misses++
	res.Value = c.db.Load(key)
	cache.Put(key, res.Value)
	return res
}

// Stats returns hit/miss counters and cache sizes.
func (c *Cluster) Stats() domain.ClusterStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := domain.ClusterStats{Hits: c.hits, Misses: c.misses, Items: map[string]int{}}
	for n, l := range c.caches {
		s.Items[n] = l.Len()
	}
	return s
}

// Ring describes the ring, if the cluster routes with one.
func (c *Cluster) Ring() domain.RingView {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := domain.RingView{Nodes: c.router.Nodes()}
	if r, ok := c.router.(*hashring.Ring); ok {
		v.Ownership = r.Ownership()
		for _, p := range r.Points() {
			v.Points = append(v.Points, domain.VNode{Position: p.Pos, Node: p.Node})
		}
		v.VNodes = len(v.Points)
	}
	return v
}
