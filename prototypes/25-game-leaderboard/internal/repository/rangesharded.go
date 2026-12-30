package repository

import (
	"sync"

	"prototypes/25-game-leaderboard/internal/domain"
)

// RangeSharded is the chapter's fixed partitioning: shard i holds the scores
// [i*width, (i+1)*width), the last one everything above. The top is in the
// highest shard and a rank is "my place in my shard + sizes of higher shards".
// The price: the application tracks which shard each user is in and moves them.
type RangeSharded struct {
	mu     sync.RWMutex // makes a move between shards atomic for readers
	width  int64
	shards []*SortedSet
	where  map[string]int // user -> shard (a cache or MySQL table in production)
	Moves  int
}

func NewRangeSharded(n int, width int64) *RangeSharded {
	r := &RangeSharded{width: width, where: map[string]int{}}
	for range n {
		r.shards = append(r.shards, NewSortedSet())
	}
	return r
}

func (r *RangeSharded) shardFor(score int64) int {
	return int(min(max(score/r.width, 0), int64(len(r.shards)-1)))
}

// set writes under r.mu.
func (r *RangeSharded) set(user string, score, seq int64) {
	to := r.shardFor(score)
	if from, ok := r.where[user]; ok && from != to {
		r.shards[from].Remove(user)
		r.Moves++
	}
	r.where[user] = to
	r.shards[to].Set(user, score, seq)
}

func (r *RangeSharded) Set(user string, score, seq int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.set(user, score, seq)
}

func (r *RangeSharded) score(user string) (int64, bool) {
	i, ok := r.where[user]
	if !ok {
		return 0, false
	}
	return r.shards[i].Score(user)
}

func (r *RangeSharded) IncrBy(user string, points, seq int64) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, _ := r.score(user)
	r.set(user, old+points, seq)
	return old + points
}

func (r *RangeSharded) Score(user string) (int64, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.score(user)
}

func (r *RangeSharded) higher(i int) (n int) {
	for _, s := range r.shards[i+1:] {
		n += s.Len() // O(1) per shard
	}
	return n
}

func (r *RangeSharded) Rank(user string) (domain.Entry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.where[user]
	if !ok {
		return domain.Entry{}, false
	}
	e, _ := r.shards[i].Rank(user)
	above := r.higher(i)
	e.Rank += above
	e.Position += above
	return e, true
}

func (r *RangeSharded) CountAbove(score int64) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.countAbove(score)
}

func (r *RangeSharded) countAbove(score int64) int {
	i := r.shardFor(score)
	return r.shards[i].CountAbove(score) + r.higher(i)
}

func (r *RangeSharded) Range(from, n int) []domain.Entry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	from = max(from, 1)
	skip, out := from-1, []domain.Entry{}
	for i := len(r.shards) - 1; i >= 0 && len(out) < n; i-- {
		size := r.shards[i].Len()
		if skip >= size {
			skip -= size
			continue
		}
		out = append(out, entries(r.shards[i].keysAt(skip+1, n-len(out)))...)
		skip = 0
	}
	return withRanks(out, from, r.countAbove)
}

func (r *RangeSharded) Len() (n int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.where)
}

// Sizes shows how balanced the partitions are.
func (r *RangeSharded) Sizes() (out []int) {
	for _, s := range r.shards {
		out = append(out, s.Len())
	}
	return out
}
