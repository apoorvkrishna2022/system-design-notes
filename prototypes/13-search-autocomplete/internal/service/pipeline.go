// Package service holds the two halves of chapter 13: data gathering
// (collect -> log -> aggregate -> build) and the query service.
package service

import (
	"math"
	"slices"
	"sync/atomic"
	"time"

	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/repository"
)

// Collector records searches. With SampleEvery = N only every Nth search is
// written, weighted N: popular queries keep their rank at a fraction of the
// storage, rare ones may vanish (which hardly matters for suggestions).
type Collector struct {
	Log         repository.QueryLog
	SampleEvery int
	seen        atomic.Int64
}

func (c *Collector) Record(query string, at time.Time) error {
	q := domain.Normalize(query)
	if q == "" || q[len(q)-1] == ' ' {
		return nil
	}
	n := max(1, c.SampleEvery)
	if c.seen.Add(1)%int64(n) != 0 {
		return nil
	}
	return c.Log.Append(domain.LogEntry{At: at, Weight: n, Query: q})
}

// Aggregate turns the raw log into a frequency table. With a half-life, a
// search counts half as much for every half-life of age, so a rising query can
// overtake an old favourite. Without one (0), all history weighs the same.
// Queries scoring below minScore are dropped: they would bloat the trie.
func Aggregate(log repository.QueryLog, now time.Time, halfLife time.Duration, minScore float64) ([]domain.Suggestion, error) {
	scores := map[string]float64{}
	err := log.Scan(func(e domain.LogEntry) {
		w := float64(e.Weight)
		if halfLife > 0 {
			w *= math.Exp2(-float64(now.Sub(e.At)) / float64(halfLife))
		}
		scores[e.Query] += w
	})
	if err != nil {
		return nil, err
	}
	var out []domain.Suggestion
	for q, s := range scores {
		if s >= minScore {
			out = append(out, domain.Suggestion{Query: q, Score: s})
		}
	}
	slices.SortFunc(out, func(a, b domain.Suggestion) int {
		if domain.Better(a, b) {
			return -1
		}
		return 1
	})
	return out, nil
}
