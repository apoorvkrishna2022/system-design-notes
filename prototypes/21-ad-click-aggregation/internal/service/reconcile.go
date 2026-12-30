package service

import (
	"cmp"
	"math"
	"slices"

	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/repository"
)

// Mismatch is one aggregated number that disagrees with the raw data.
type Mismatch struct {
	Key         domain.Key
	Stored, Raw int64
}

// Recalculate replays raw data through the SAME aggregator code with unlimited
// patience (the Kappa idea: one code path for live and historical data), then
// compares the result with what the live pipeline stored.
func Recalculate(raw repository.RawStore, live repository.AggregateStore) ([]Mismatch, error) {
	log := repository.NewMemoryEventLog(1)
	if err := raw.Scan(func(c domain.Click) { log.Append(0, c) }); err != nil {
		return nil, err
	}
	batch := repository.NewSplitStore(false) // scratch space, no crashes
	if _, err := Run(log, batch, Config{WatermarkDelay: math.MaxInt64 / 2}, math.MaxInt32); err != nil {
		return nil, err
	}
	truth := map[domain.Key]int64{}
	batch.Range(0, math.MaxInt64, func(k domain.Key, v int64) { truth[k] = v })
	var out []Mismatch
	live.Range(0, math.MaxInt64, func(k domain.Key, v int64) {
		if truth[k] != v {
			out = append(out, Mismatch{k, v, truth[k]})
		}
		delete(truth, k)
	})
	for k, v := range truth {
		out = append(out, Mismatch{k, 0, v})
	}
	slices.SortFunc(out, func(a, b Mismatch) int { return cmp.Compare(encodeKey(a.Key), encodeKey(b.Key)) })
	return out, nil
}

// Repair applies the difference as a correction. It keeps the offsets as they
// are, so it must use a partition number no aggregator owns.
func Repair(store repository.AggregateStore, diffs []Mismatch) error {
	cp := domain.Checkpoint{Partition: -1}
	for _, d := range diffs {
		cp.Rows = append(cp.Rows, domain.Row{Key: d.Key, Delta: d.Raw - d.Stored})
	}
	return store.Commit(cp)
}
