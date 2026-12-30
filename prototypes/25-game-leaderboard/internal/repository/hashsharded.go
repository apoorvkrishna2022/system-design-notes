package repository

import (
	"sync"
	"sync/atomic"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/hashslot"
	"prototypes/25-game-leaderboard/internal/skiplist"
)

// HashSharded spreads players by hash slot (Redis Cluster). Writes scale
// evenly and need no lookup table, but no shard knows the global order: reads
// must SCATTER to every shard and GATHER the answers.
type HashSharded struct {
	shards []*SortedSet
	// cost counters
	Calls       atomic.Int64 // shard requests
	Transferred atomic.Int64 // entries shipped to the application
}

func NewHashSharded(n int) *HashSharded {
	h := &HashSharded{}
	for range n {
		h.shards = append(h.shards, NewSortedSet())
	}
	return h
}

func (h *HashSharded) shard(user string) *SortedSet {
	h.Calls.Add(1)
	return h.shards[hashslot.Node(user, len(h.shards))]
}

// scatter runs fn on all shards in parallel.
func (h *HashSharded) scatter(fn func(i int, s *SortedSet)) {
	var wg sync.WaitGroup
	for i, s := range h.shards {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.Calls.Add(1)
			fn(i, s)
		}()
	}
	wg.Wait()
}

func (h *HashSharded) Set(user string, score, seq int64) { h.shard(user).Set(user, score, seq) }
func (h *HashSharded) IncrBy(user string, points, seq int64) int64 {
	return h.shard(user).IncrBy(user, points, seq)
}
func (h *HashSharded) Score(user string) (int64, bool) { return h.shard(user).Score(user) }

func (h *HashSharded) sum(count func(*SortedSet) int) (total int) {
	parts := make([]int, len(h.shards))
	h.scatter(func(i int, s *SortedSet) { parts[i] = count(s) })
	for _, p := range parts {
		total += p
	}
	return total
}

func (h *HashSharded) CountAbove(score int64) int {
	return h.sum(func(s *SortedSet) int { return s.CountAbove(score) })
}

// Rank asks every shard how many of its players are ahead of this one.
func (h *HashSharded) Rank(user string) (domain.Entry, bool) {
	k, ok := h.shard(user).Key(user)
	if !ok {
		return domain.Entry{}, false
	}
	pos := h.sum(func(s *SortedSet) int { return s.CountBefore(k) })
	return domain.Entry{User: user, Score: k.Score, Position: pos + 1, Rank: h.CountAbove(k.Score) + 1}, true
}

// Range must ask each shard for its first from+n-1 players, because all of
// them might come from one shard, then k-way merge. Deep pages get expensive.
func (h *HashSharded) Range(from, n int) []domain.Entry {
	from = max(from, 1)
	parts := make([][]skiplist.Key, len(h.shards))
	h.scatter(func(i int, s *SortedSet) {
		parts[i] = s.keysAt(1, from+n-1)
		h.Transferred.Add(int64(len(parts[i])))
	})
	merged := merge(parts, from+n-1)
	return withRanks(entries(merged[min(from-1, len(merged)):]), from, h.CountAbove)
}

func (h *HashSharded) Len() int { return h.sum((*SortedSet).Len) }

// merge combines sorted lists with a binary heap holding the head of each
// list: O(total log shards).
func merge(lists [][]skiplist.Key, limit int) []skiplist.Key {
	heap := make([]int, 0, len(lists)) // indexes of non-empty lists
	less := func(a, b int) bool { return lists[heap[a]][0].Before(lists[heap[b]][0]) }
	down := func(i int) {
		for {
			c := 2*i + 1
			if c >= len(heap) {
				return
			}
			if c+1 < len(heap) && less(c+1, c) {
				c++
			}
			if !less(c, i) {
				return
			}
			heap[i], heap[c] = heap[c], heap[i]
			i = c
		}
	}
	for i, l := range lists {
		if len(l) > 0 {
			heap = append(heap, i)
		}
	}
	for i := len(heap)/2 - 1; i >= 0; i-- {
		down(i)
	}
	var out []skiplist.Key
	for len(heap) > 0 && len(out) < limit {
		l := heap[0]
		out = append(out, lists[l][0])
		lists[l] = lists[l][1:]
		if len(lists[l]) == 0 {
			heap[0] = heap[len(heap)-1]
			heap = heap[:len(heap)-1]
		}
		down(0)
	}
	return out
}
