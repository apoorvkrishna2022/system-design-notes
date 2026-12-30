package repository

import (
	"maps"
	"slices"
	"sync"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/lru"
)

// MemoryGraph stores both directions of every follow edge, because fan-out
// asks "who follows X?" and feed building asks "whom does X follow?".
type MemoryGraph struct {
	mu                   sync.RWMutex
	followers, following map[domain.UserID]map[domain.UserID]bool
	muted                map[domain.UserID]map[domain.UserID]bool
	stats                *Stats
}

// NewMemoryGraph returns an empty graph.
func NewMemoryGraph(stats *Stats) *MemoryGraph {
	return &MemoryGraph{stats: stats, followers: map[domain.UserID]map[domain.UserID]bool{},
		following: map[domain.UserID]map[domain.UserID]bool{}, muted: map[domain.UserID]map[domain.UserID]bool{}}
}

func add(m map[domain.UserID]map[domain.UserID]bool, k, v domain.UserID) {
	if m[k] == nil {
		m[k] = map[domain.UserID]bool{}
	}
	m[k][v] = true
}

func (g *MemoryGraph) Follow(follower, followee domain.UserID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	add(g.following, follower, followee)
	add(g.followers, followee, follower)
}

func (g *MemoryGraph) list(m map[domain.UserID]map[domain.UserID]bool, u domain.UserID) []domain.UserID {
	g.stats.DBReads.Add(1)
	g.mu.RLock()
	defer g.mu.RUnlock()
	return slices.Sorted(maps.Keys(m[u]))
}

func (g *MemoryGraph) Followers(u domain.UserID) []domain.UserID { return g.list(g.followers, u) }
func (g *MemoryGraph) Following(u domain.UserID) []domain.UserID { return g.list(g.following, u) }

func (g *MemoryGraph) FollowerCount(u domain.UserID) int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.followers[u])
}

func (g *MemoryGraph) Mute(u, muted domain.UserID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	add(g.muted, u, muted)
}

func (g *MemoryGraph) Muted(u domain.UserID) map[domain.UserID]bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return maps.Clone(g.muted[u])
}

// CachedGraph is the SOCIAL GRAPH CACHE: the "whom do I follow" and "mute"
// lists are read on every feed request and change rarely.
type CachedGraph struct {
	GraphRepository
	stats     *Stats
	following *lru.Cache[domain.UserID, []domain.UserID]
	mu        sync.Mutex // orders fills against invalidations
}

// NewCachedGraph wraps g.
func NewCachedGraph(g GraphRepository, stats *Stats) *CachedGraph {
	return &CachedGraph{GraphRepository: g, stats: stats, following: lru.New[domain.UserID, []domain.UserID](100_000)}
}

func (c *CachedGraph) Following(u domain.UserID) []domain.UserID {
	c.stats.CacheReads.Add(1)
	if v, ok := c.following.Get(u); ok {
		return v
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.GraphRepository.Following(u)
	c.following.Put(u, v)
	return v
}

func (c *CachedGraph) Follow(follower, followee domain.UserID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.GraphRepository.Follow(follower, followee)
	c.following.Delete(follower)
}
