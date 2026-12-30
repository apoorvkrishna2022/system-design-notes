package repository

import (
	"sync"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/lru"
	"prototypes/11-news-feed/internal/singleflight"
)

const hotAfter = 3 // cache hits before a post is promoted to the hot cache

// CachedPosts is the CONTENT CACHE in front of the post database. It has two
// tiers: a normal one, and a small hot one that a burst of ordinary posts
// cannot flush popular posts out of. It implements PostRepository, so the
// services do not know it is there.
type CachedPosts struct {
	PostRepository // writes and author queries go to the database
	stats          *Stats
	normal, hot    *lru.Cache[domain.PostID, domain.Post]
	hits           *lru.Cache[domain.PostID, int]
	flight         singleflight.Group[domain.PostID, domain.Post]
	// fill stops a reader that loaded a post just before it was deleted from
	// putting it back into the cache afterwards.
	fill sync.RWMutex
	// Coalesce turns the thundering-herd protection on.
	Coalesce bool
}

// NewCachedPosts wraps db.
func NewCachedPosts(db PostRepository, stats *Stats) *CachedPosts {
	return &CachedPosts{
		PostRepository: db, stats: stats, Coalesce: true,
		normal: lru.New[domain.PostID, domain.Post](50_000),
		hot:    lru.New[domain.PostID, domain.Post](1_000),
		hits:   lru.New[domain.PostID, int](50_000),
	}
}

func (c *CachedPosts) Get(ids []domain.PostID) map[domain.PostID]domain.Post {
	c.stats.CacheReads.Add(1) // one multi-get
	c.fill.RLock()
	defer c.fill.RUnlock()
	out := map[domain.PostID]domain.Post{}
	var missing []domain.PostID
	for _, id := range ids {
		if p, ok := c.hot.Get(id); ok {
			out[id] = p
		} else if p, ok := c.normal.Get(id); ok {
			out[id] = p
			n, _ := c.hits.Get(id)
			c.hits.Put(id, n+1) // approximate on purpose: a lost count is fine
			if n+1 >= hotAfter {
				c.hot.Put(id, p)
			}
		} else {
			missing = append(missing, id)
		}
	}
	if len(missing) == 1 && c.Coalesce {
		id := missing[0]
		if p, ok := c.flight.Do(id, func() (domain.Post, bool) {
			p, ok := c.PostRepository.Get(missing)[id]
			if ok {
				c.normal.Put(id, p)
			}
			return p, ok
		}); ok {
			out[id] = p
		}
		return out
	}
	if len(missing) > 0 {
		for id, p := range c.PostRepository.Get(missing) {
			c.normal.Put(id, p)
			out[id] = p
		}
	}
	return out
}

func (c *CachedPosts) Delete(id domain.PostID) {
	c.fill.Lock()
	defer c.fill.Unlock()
	c.PostRepository.Delete(id)
	c.normal.Delete(id)
	c.hot.Delete(id)
}
