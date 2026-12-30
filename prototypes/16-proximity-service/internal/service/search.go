// Package service is the business logic. It sees storage only through the
// repository interfaces handed to its constructors.
package service

import (
	"sync"

	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/geohash"
	"prototypes/16-proximity-service/internal/lru"
	"prototypes/16-proximity-service/internal/pqueue"
	"prototypes/16-proximity-service/internal/repository"
)

// CellIndex is the geohash table: a spatial index that can also list one cell.
type CellIndex interface {
	repository.SpatialIndex
	Cell(prefix string) []int
}

// NearestIndex is a spatial index that can answer k-nearest queries.
type NearestIndex interface {
	repository.SpatialIndex
	Nearest(p domain.Point, k int) (hits []domain.Hit, examined int)
}

// LBS is the location-based service: read-only towards users, with its own
// replica of the geospatial indexes and two caches.
type LBS struct {
	mu      sync.RWMutex // many searches, occasional index update
	repo    repository.BusinessRepository
	cells   CellIndex
	nearest NearestIndex
	applied int // replication offset

	CellCache   *lru.Cache[string, []int]        // geohash -> business ids ("geohash Redis")
	DetailCache *lru.Cache[int, domain.Business] // id -> row ("business info Redis")
}

func NewLBS(repo repository.BusinessRepository, cells CellIndex, nearest NearestIndex) *LBS {
	return &LBS{repo: repo, cells: cells, nearest: nearest,
		CellCache: lru.New[string, []int](5000), DetailCache: lru.New[int, domain.Business](10000)}
}

// Sync applies pending changes (the chapter's nightly batch / replica apply)
// and invalidates exactly the cache entries each change touches.
func (s *LBS) Sync() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	changes := s.repo.ChangesSince(s.applied)
	for _, c := range changes {
		id := c.Business.ID
		if old, ok := s.cells.Location(id); ok {
			s.invalidate(old)
			s.cells.Remove(id)
			s.nearest.Remove(id)
		}
		if !c.Deleted {
			s.cells.Put(id, c.Business.Loc)
			s.nearest.Put(id, c.Business.Loc)
			s.invalidate(c.Business.Loc)
		}
		s.DetailCache.Delete(id)
	}
	s.applied += len(changes)
	return len(changes)
}

// invalidate drops every cached cell containing p: one per precision level.
func (s *LBS) invalidate(p domain.Point) {
	h := geohash.Encode(p, 9)
	for i := 0; i <= len(h); i++ {
		s.CellCache.Delete(h[:i])
	}
}

// Result is a business with its distance from the searcher.
type Result struct {
	domain.Business
	Meters float64 `json:"meters"`
}

// Search is the chapter's final algorithm: pick a precision, read own cell +
// neighbours (cache first), filter by real distance, rank, hydrate.
func (s *LBS) Search(c domain.Point, radius float64, limit int) []Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cells := geohash.Cover(c, radius)
	lists := make([][]int, len(cells))
	var wg sync.WaitGroup // parallel cache reads, like pipelined Redis calls
	for i, cell := range cells {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids, ok := s.CellCache.Get(cell)
			if !ok {
				ids = s.cells.Cell(cell)
				s.CellCache.Put(cell, ids)
			}
			lists[i] = ids
		}()
	}
	wg.Wait()
	// Rank by distance with a priority queue (ties by id).
	ranked := pqueue.New(func(a, b domain.Hit) bool {
		return a.Meters < b.Meters || (a.Meters == b.Meters && a.ID < b.ID)
	})
	for _, ids := range lists {
		for _, id := range ids {
			if p, ok := s.cells.Location(id); ok {
				if d := domain.Distance(c, p); d <= radius {
					ranked.Push(domain.Hit{ID: id, Meters: d})
				}
			}
		}
	}
	out := []Result{}
	for ranked.Len() > 0 && len(out) < limit {
		out = s.hydrate(out, ranked.Pop())
	}
	return out
}

// Nearest answers a k-nearest query from the quadtree.
func (s *LBS) Nearest(c domain.Point, k int) []Result {
	s.mu.RLock()
	defer s.mu.RUnlock()
	hits, _ := s.nearest.Nearest(c, k)
	out := []Result{}
	for _, h := range hits {
		out = s.hydrate(out, h)
	}
	return out
}

func (s *LBS) hydrate(out []Result, h domain.Hit) []Result {
	b, ok := s.DetailCache.Get(h.ID)
	if !ok {
		if b, ok = s.repo.Get(h.ID); !ok {
			return out // deleted on the primary, index not synced yet
		}
		s.DetailCache.Put(h.ID, b)
	}
	return append(out, Result{b, h.Meters})
}
