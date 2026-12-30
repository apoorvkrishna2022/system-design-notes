package repository

import (
	"runtime"
	"sync"

	"prototypes/11-news-feed/internal/domain"
)

// MemoryCounters is the ACTION cache (who liked) plus the COUNTER cache.
type MemoryCounters struct {
	mu     sync.Mutex
	liked  map[domain.PostID]map[domain.UserID]bool
	counts map[domain.PostID]int
}

// NewMemoryCounters returns empty counters.
func NewMemoryCounters() *MemoryCounters {
	return &MemoryCounters{liked: map[domain.PostID]map[domain.UserID]bool{}, counts: map[domain.PostID]int{}}
}

// Like checks and counts under one lock (Redis: SADD then INCR in a script).
func (c *MemoryCounters) Like(id domain.PostID, u domain.UserID) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.liked[id] == nil {
		c.liked[id] = map[domain.UserID]bool{}
	}
	if !c.liked[id][u] {
		c.liked[id][u] = true
		c.counts[id]++
	}
	return c.counts[id]
}

func (c *MemoryCounters) Likes(id domain.PostID) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[id]
}

func (c *MemoryCounters) Liked(id domain.PostID, u domain.UserID) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.liked[id][u]
}

// NaiveCounters is the BAD design: read the count, then write count+1 in a
// second step. Concurrent likes read the same value and overwrite each other.
type NaiveCounters struct{ *MemoryCounters }

func (c NaiveCounters) Like(id domain.PostID, _ domain.UserID) int {
	n := c.Likes(id)
	runtime.Gosched() // the network hop between the read and the write
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[id] = n + 1
	return n + 1
}
