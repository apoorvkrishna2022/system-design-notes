package repository

import (
	"slices"
	"sync"

	"prototypes/11-news-feed/internal/domain"
)

// MemoryFeeds is the NEWS FEED CACHE (Redis lists in production). It stores ids
// only, never post bodies, and keeps at most max of them per user, which is why
// memory stays predictable.
type MemoryFeeds struct {
	mu    sync.RWMutex
	max   int
	feeds map[domain.UserID][]domain.PostID // ascending: newest at the end
	stats *Stats
}

// NewMemoryFeeds keeps at most max ids per user.
func NewMemoryFeeds(max int, stats *Stats) *MemoryFeeds {
	return &MemoryFeeds{max: max, stats: stats, feeds: map[domain.UserID][]domain.PostID{}}
}

func (f *MemoryFeeds) Create(u domain.UserID) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.feeds[u]; ok {
		return false
	}
	f.feeds[u] = []domain.PostID{}
	return true
}

// Insert keeps the list sorted, so fan-out workers may finish out of order, and
// a redelivered queue message cannot create a duplicate.
func (f *MemoryFeeds) Insert(u domain.UserID, id domain.PostID) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids, ok := f.feeds[u]
	if !ok {
		return false
	}
	f.stats.CacheWrites.Add(1)
	if i, found := slices.BinarySearch(ids, id); !found {
		ids = slices.Insert(ids, i, id)
		if len(ids) > f.max {
			ids = slices.Delete(ids, 0, len(ids)-f.max)
		}
		f.feeds[u] = ids
	}
	return true
}

func (f *MemoryFeeds) Before(u domain.UserID, cursor domain.PostID, n int) ([]domain.PostID, bool) {
	f.stats.CacheReads.Add(1)
	f.mu.RLock()
	defer f.mu.RUnlock()
	ids, ok := f.feeds[u]
	end := len(ids)
	if cursor != 0 {
		end, _ = slices.BinarySearch(ids, cursor)
	}
	out := slices.Clone(ids[max(0, end-n):end])
	slices.Reverse(out)
	return out, ok
}

func (f *MemoryFeeds) Drop(u domain.UserID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.feeds, u)
}

// Entries is the total number of ids held, a proxy for cache memory.
func (f *MemoryFeeds) Entries() (n int) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	for _, ids := range f.feeds {
		n += len(ids)
	}
	return
}
