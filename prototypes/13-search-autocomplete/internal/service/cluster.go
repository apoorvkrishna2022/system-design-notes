package service

// Sharding and replication. Each shard holds the queries of one prefix range;
// each has several identical replicas. The router picks the shard from the
// shard map, then any live replica.

import (
	"sync/atomic"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/shardmap"
)

type Replica struct {
	Suggester
	down   atomic.Bool
	Served atomic.Int64
}

// SetDown simulates a crashed server.
func (r *Replica) SetDown(down bool) { r.down.Store(down) }

type Cluster struct {
	Map    shardmap.Map
	Shards [][]*Replica
	next   atomic.Uint64
}

// NewCluster splits the items by the shard map and loads every replica.
func NewCluster(m shardmap.Map, replicas int, items []domain.Suggestion, filter *Filter) *Cluster {
	parts := make([][]domain.Suggestion, m.Shards())
	for _, it := range items {
		i := m.Shard(shardmap.Key(it.Query))
		parts[i] = append(parts[i], it)
		// A one-letter prefix can cover several shards. Each shard's queries
		// must still be able to win for that letter, so the shard that answers
		// one-letter lookups also gets a copy.
		if j := m.Shard(it.Query[:1]); j != i {
			parts[j] = append(parts[j], it)
		}
	}
	c := &Cluster{Map: m}
	for _, p := range parts {
		var group []*Replica
		for range replicas {
			r := &Replica{Suggester: Suggester{Filter: filter}}
			r.Publish(p)
			group = append(group, r)
		}
		c.Shards = append(c.Shards, group)
	}
	return c
}

func (c *Cluster) Suggest(prefix string) ([]domain.Suggestion, error) {
	p := domain.Normalize(prefix)
	if p == "" {
		return []domain.Suggestion{}, nil
	}
	group := c.Shards[c.Map.Shard(shardmap.Key(p))]
	start := c.next.Add(1) // round robin spreads the load
	for i := range group {
		r := group[(start+uint64(i))%uint64(len(group))]
		if !r.down.Load() {
			r.Served.Add(1)
			return r.Suggest(p)
		}
	}
	return nil, domain.ErrShardDown
}
