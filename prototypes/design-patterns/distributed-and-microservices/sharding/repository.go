package main

import "sync"

// ShardedRepository presents many databases as one.
type ShardedRepository struct {
	mu     sync.RWMutex
	router Router
	shards []map[string]int // userID -> order total
}

func NewShardedRepository(r Router, n int) *ShardedRepository {
	s := &ShardedRepository{router: r}
	for range n {
		s.shards = append(s.shards, map[string]int{})
	}
	return s
}

func (s *ShardedRepository) Add(user string, amount int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shards[s.router.Shard(user)][user] += amount
}

// Get touches exactly one shard: the query includes the shard key.
func (s *ShardedRepository) Get(user string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.shards[s.router.Shard(user)][user]
}

// Total has no shard key, so it must scatter to every shard and gather.
func (s *ShardedRepository) Total() (sum int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sh := range s.shards {
		for _, v := range sh {
			sum += v
		}
	}
	return sum
}

func (s *ShardedRepository) Sizes() []int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []int
	for _, sh := range s.shards {
		out = append(out, len(sh))
	}
	return out
}

// Reshard switches router and moves rows; it returns how many moved. A real
// system copies in the background while still serving.
func (s *ShardedRepository) Reshard(r Router, n int) (moved int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(s.shards) < n {
		s.shards = append(s.shards, map[string]int{})
	}
	for i, sh := range s.shards {
		for user, v := range sh {
			if to := r.Shard(user); to != i {
				s.shards[to][user] = v
				delete(sh, user)
				moved++
			}
		}
	}
	s.router = r
	return moved
}
