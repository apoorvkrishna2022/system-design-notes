package service

import (
	"maps"
	"slices"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/lru"
	"prototypes/20-metrics-monitoring/internal/querylang"
	"prototypes/20-metrics-monitoring/internal/repository"
)

// QueryService decouples dashboards and alerting from the database, and caches
// what dashboards ask for again and again.
type QueryService struct {
	repo  repository.SeriesRepository
	cache *lru.Cache[[]domain.Value]
}

func NewQueryService(repo repository.SeriesRepository, cacheTTL int64) *QueryService {
	return &QueryService{repo, lru.New[[]domain.Value](100, cacheTTL)}
}

// CacheCounts returns cache hits and misses.
func (s *QueryService) CacheCounts() (hits, misses int) { return s.cache.Counts() }

// Cached answers from the cache when the same expression was asked recently.
func (s *QueryService) Cached(expr string, now int64) (vals []domain.Value, hit bool, err error) {
	if v, ok := s.cache.Get(expr, now); ok {
		return v, true, nil
	}
	v, err := s.Instant(expr, now)
	if err == nil {
		s.cache.Put(expr, v, now)
	}
	return v, false, err
}

// Instant evaluates expr as of time t, without the cache (alerting needs
// fresh data).
func (s *QueryService) Instant(expr string, t int64) ([]domain.Value, error) {
	q, err := querylang.Parse(expr)
	if err != nil {
		return nil, err
	}
	data, err := s.repo.Select(q.Matchers, t-q.Range, t)
	if err != nil {
		return nil, err
	}
	var vals []domain.Value
	for _, d := range data {
		if v, ok := reduce(q.Func, d.Points); ok {
			l := d.Labels.Clone()
			delete(l, domain.NameLabel)
			vals = append(vals, domain.Value{Labels: l, V: v})
		}
	}
	if q.Agg != "" {
		vals = aggregate(q, vals)
	}
	if q.Op != "" {
		vals = slices.DeleteFunc(vals, func(v domain.Value) bool {
			return q.Op == ">" && !(v.V > q.Limit) || q.Op == "<" && !(v.V < q.Limit)
		})
	}
	return vals, nil
}

// reduce turns the points of one series into one number.
func reduce(fn string, ps []domain.Point) (float64, bool) {
	total := ps[0]
	for _, p := range ps[1:] {
		total.Merge(p)
	}
	switch fn {
	case "":
		return total.Last, true
	case "avg_over_time":
		return total.Sum / float64(total.Count), true
	case "max_over_time":
		return total.Max, true
	}
	// rate: per-second increase of a counter. A drop means the process
	// restarted and the counter began again at zero.
	if len(ps) < 2 {
		return 0, false
	}
	increase, prev := 0.0, ps[0].First
	for _, p := range ps {
		for _, v := range []float64{p.First, p.Last} {
			if v >= prev {
				increase += v - prev
			} else {
				increase += v
			}
			prev = v
		}
	}
	return increase / (float64(ps[len(ps)-1].T-ps[0].T) / 1000), true
}

// aggregate combines series that share the values of the `by` labels.
func aggregate(q domain.Query, in []domain.Value) []domain.Value {
	groups := map[string][]float64{}
	labels := map[string]domain.Labels{}
	for _, v := range in {
		l := domain.Labels{}
		for _, k := range q.By {
			l[k] = v.Labels[k]
		}
		key := l.String()
		groups[key] = append(groups[key], v.V)
		labels[key] = l
	}
	var out []domain.Value
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		vs := groups[key]
		var r float64
		switch q.Agg {
		case "max":
			r = slices.Max(vs)
		case "min":
			r = slices.Min(vs)
		case "count":
			r = float64(len(vs))
		default:
			for _, v := range vs {
				r += v
			}
			if q.Agg == "avg" {
				r /= float64(len(vs))
			}
		}
		out = append(out, domain.Value{Labels: labels[key], V: r})
	}
	return out
}
