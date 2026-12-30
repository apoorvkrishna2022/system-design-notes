package repository

import (
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
)

// NaiveStore is the "just use a table" design: one row per sample carrying all
// its labels, and every query scans every row. It is correct, and it is the
// baseline the real store is measured against.
type NaiveStore struct {
	mu   sync.RWMutex
	rows []domain.LabeledSample
}

func (n *NaiveStore) Append(l domain.Labels, s domain.Sample) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.rows = append(n.rows, domain.LabeledSample{Labels: l.Clone(), Sample: s})
	return nil
}

func (n *NaiveStore) Select(ms []domain.Matcher, from, to int64) ([]domain.SeriesData, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	byKey := map[string]int{}
	var out []domain.SeriesData
next:
	for _, r := range n.rows {
		if r.T <= from || r.T > to {
			continue
		}
		for _, m := range ms {
			if !m.Matches(r.Labels) {
				continue next
			}
		}
		key := r.Labels.String()
		i, ok := byKey[key]
		if !ok {
			i = len(out)
			byKey[key] = i
			out = append(out, domain.SeriesData{Labels: r.Labels})
		}
		out[i].Points = append(out[i].Points, domain.PointOf(r.Sample))
	}
	return out, nil
}

func (n *NaiveStore) Compact(int64) error { return nil }

func (n *NaiveStore) Stats() (st domain.Stats) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	seen := map[string]bool{}
	for _, r := range n.rows {
		key := r.Labels.String()
		seen[key] = true
		st.RawBytes += len(key) + 16 // labels repeated on every row
	}
	st.Series, st.Raw = len(seen), len(n.rows)
	return st
}
