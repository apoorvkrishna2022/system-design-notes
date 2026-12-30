package service

import (
	"errors"
	"sync"

	"prototypes/21-ad-click-aggregation/internal/repository"
)

// Run drains every partition in parallel (one aggregate node each), then
// closes the remaining windows. It returns the combined counters.
func Run(log repository.EventLog, store repository.AggregateStore, cfg Config, batch int) (total Stats, err error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	for p := range log.Partitions() {
		wg.Go(func() {
			a, e := NewAggregator(p, log, store, cfg)
			for e == nil {
				var n int
				if n, e = a.Step(batch); n == 0 {
					break
				}
			}
			if e == nil {
				e = a.Flush()
			}
			mu.Lock()
			defer mu.Unlock()
			err = errors.Join(err, e)
			s := a.Stats()
			total.Processed += s.Processed
			total.Duplicates += s.Duplicates
			total.Corrections += s.Corrections
			total.Dropped += s.Dropped
			total.Windows += s.Windows
			total.EmitDelay += s.EmitDelay
		})
	}
	wg.Wait()
	return total, err
}
