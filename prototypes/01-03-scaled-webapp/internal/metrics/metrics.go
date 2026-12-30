// Package metrics measures latency and throughput.
package metrics

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// Histogram records latencies in exponential buckets, as metrics systems do:
// constant memory however many requests, at the cost of about 10% precision.
type Histogram struct {
	buckets [128]int
	count   int
}

const histBase = 1.1 // each bucket is 10% wider than the previous
const histMin = float64(100 * time.Microsecond)

func (h *Histogram) Observe(d time.Duration) {
	i := 0
	if float64(d) > histMin {
		i = int(math.Log(float64(d)/histMin) / math.Log(histBase))
	}
	h.buckets[min(i, len(h.buckets)-1)]++
	h.count++
}

// Quantile walks the buckets until q of all observations are covered.
func (h *Histogram) Quantile(q float64) time.Duration {
	want := int(math.Ceil(q * float64(h.count)))
	seen := 0
	for i, n := range h.buckets {
		seen += n
		if seen >= want && n > 0 {
			return time.Duration(histMin * math.Pow(histBase, float64(i+1)))
		}
	}
	return 0
}

type LoadResult struct {
	Requests, Errors int
	RPS              float64
	P50, P99         time.Duration
}

func (r LoadResult) String() string {
	return fmt.Sprintf("%6.0f req/s  p50 %-6s p99 %-6s errors %d/%d", r.RPS,
		r.P50.Round(time.Millisecond), r.P99.Round(time.Millisecond), r.Errors, r.Requests)
}

// RunLoad sends total requests from `clients` concurrent users (closed loop:
// each user waits for a reply before sending the next).
func RunLoad(clients, total int, do func(i int) bool) LoadResult {
	var (
		mu   sync.Mutex
		h    Histogram
		errs int
		wg   sync.WaitGroup
		next int
	)
	start := time.Now()
	for c := 0; c < clients; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				i := next
				next++
				mu.Unlock()
				if i >= total {
					return
				}
				t := time.Now()
				ok := do(i)
				d := time.Since(t)
				mu.Lock()
				h.Observe(d)
				if !ok {
					errs++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return LoadResult{Requests: total, Errors: errs, RPS: float64(total) / time.Since(start).Seconds(),
		P50: h.Quantile(0.5), P99: h.Quantile(0.99)}
}
