package service

import (
	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/hashing"
	"prototypes/21-ad-click-aggregation/internal/repository"
	"prototypes/21-ad-click-aggregation/internal/topk"
	"prototypes/21-ad-click-aggregation/internal/window"
)

// Query answers the two API questions from the aggregated data.
type Query struct{ Store repository.AggregateStore }

// Count returns the clicks of one ad in minutes [from, to).
func (q Query) Count(adID, filter string, from, to int64) (n int64) {
	for m := window.Tumbling(from, domain.Minute); m < to; m += domain.Minute {
		n += q.Store.Get(domain.Key{Minute: m, AdID: adID, Filter: filter})
	}
	return n
}

// TopAds returns the n most clicked ads of the sliding window of the given
// number of minutes ending at end. It is a reduce tree: sum per ad, let each
// reducer node find its local top n, then merge those short lists. This is
// only exact because every ad's TOTAL lives on exactly one reducer.
func (q Query) TopAds(n, minutes int, filter string, end int64) []domain.AdCount {
	const reducers = 3
	sums := [reducers]map[string]int64{}
	for i := range sums {
		sums[i] = map[string]int64{}
	}
	starts := window.Sliding(end, int64(minutes)*domain.Minute, domain.Minute)
	if len(starts) == 0 {
		return nil
	}
	q.Store.Range(starts[0], window.Tumbling(end, domain.Minute), func(k domain.Key, v int64) {
		if k.Filter == filter {
			sums[hashing.Partition(k.AdID, reducers)][k.AdID] += v
		}
	})
	var local [][]domain.AdCount
	for _, shard := range sums {
		h := topk.New(n)
		for ad, c := range shard {
			h.Offer(domain.AdCount{AdID: ad, Count: c})
		}
		local = append(local, h.Sorted())
	}
	return Merge(n, local...)
}

// Merge is the final reduce node.
func Merge(n int, lists ...[]domain.AdCount) []domain.AdCount {
	h := topk.New(n)
	for _, l := range lists {
		for _, x := range l {
			h.Offer(x)
		}
	}
	return h.Sorted()
}
