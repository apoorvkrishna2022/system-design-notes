package service

// The BAD way to refresh, kept for comparison: empty the live index and insert
// the new data into it. Each step is locked, so there is no data race, yet
// readers can still see a half-built index. Locks protect memory, not meaning.

import (
	"strings"
	"sync"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/topk"
)

type InPlaceIndex struct {
	mu     sync.RWMutex
	scores map[string]float64
}

// Refresh rebuilds in place. halfway, if set, runs in the middle of the
// rebuild, standing for requests that arrive at that moment.
func (x *InPlaceIndex) Refresh(items []domain.Suggestion, halfway func()) {
	x.mu.Lock()
	x.scores = map[string]float64{}
	x.mu.Unlock()
	for i, it := range items {
		if i == len(items)/2 && halfway != nil {
			halfway()
		}
		x.mu.Lock()
		x.scores[it.Query] = it.Score
		x.mu.Unlock()
	}
}

func (x *InPlaceIndex) Suggest(prefix string) []domain.Suggestion {
	x.mu.RLock()
	defer x.mu.RUnlock()
	best := topk.New(domain.Results)
	for q, s := range x.scores {
		if strings.HasPrefix(q, prefix) {
			best.Offer(domain.Suggestion{Query: q, Score: s})
		}
	}
	return best.Sorted()
}
