package repository

import (
	"slices"
	"sync"

	"prototypes/11-news-feed/internal/domain"
	"prototypes/11-news-feed/internal/hashring"
)

type shard struct {
	mu       sync.RWMutex
	posts    map[domain.PostID]domain.Post
	byAuthor map[domain.UserID][]domain.PostID // ascending
}

// ShardedPosts spreads posts over several databases by AUTHOR, so that "recent
// posts of X" touches exactly one shard. The price: a very popular author makes
// one shard hot, which the content cache has to absorb.
type ShardedPosts struct {
	ring   *hashring.Ring
	shards []*shard
	stats  *Stats
	idx    sync.Map // post id -> shard number (an id-to-shard directory)
}

// NewShardedPosts creates n shards.
func NewShardedPosts(n int, stats *Stats) *ShardedPosts {
	s := &ShardedPosts{ring: hashring.New(n, 100), stats: stats}
	for range n {
		s.shards = append(s.shards, &shard{posts: map[domain.PostID]domain.Post{}, byAuthor: map[domain.UserID][]domain.PostID{}})
	}
	return s
}

func (s *ShardedPosts) Save(p domain.Post) {
	s.stats.DBWrites.Add(1)
	n := s.ring.Shard(string(p.Author))
	sh := s.shards[n]
	sh.mu.Lock()
	defer sh.mu.Unlock()
	sh.posts[p.ID] = p
	ids := sh.byAuthor[p.Author]
	i, _ := slices.BinarySearch(ids, p.ID)
	sh.byAuthor[p.Author] = slices.Insert(ids, i, p.ID)
	s.idx.Store(p.ID, n)
}

// Get costs one round trip per shard touched.
func (s *ShardedPosts) Get(ids []domain.PostID) map[domain.PostID]domain.Post {
	perShard := map[int][]domain.PostID{}
	for _, id := range ids {
		if n, ok := s.idx.Load(id); ok {
			perShard[n.(int)] = append(perShard[n.(int)], id)
		}
	}
	out := map[domain.PostID]domain.Post{}
	for n, group := range perShard {
		s.stats.DBReads.Add(1)
		sh := s.shards[n]
		sh.mu.RLock()
		for _, id := range group {
			if p, ok := sh.posts[id]; ok {
				out[id] = p
			}
		}
		sh.mu.RUnlock()
	}
	return out
}

func (s *ShardedPosts) RecentByAuthor(a domain.UserID, n int) []domain.PostID {
	s.stats.DBReads.Add(1)
	sh := s.shards[s.ring.Shard(string(a))]
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	ids := sh.byAuthor[a]
	out := slices.Clone(ids[max(0, len(ids)-n):])
	slices.Reverse(out)
	return out
}

func (s *ShardedPosts) Delete(id domain.PostID) {
	n, ok := s.idx.Load(id)
	if !ok {
		return
	}
	s.stats.DBWrites.Add(1)
	sh := s.shards[n.(int)]
	sh.mu.Lock()
	defer sh.mu.Unlock()
	p := sh.posts[id]
	delete(sh.posts, id)
	if i, found := slices.BinarySearch(sh.byAuthor[p.Author], id); found {
		sh.byAuthor[p.Author] = slices.Delete(sh.byAuthor[p.Author], i, i+1)
	}
}
