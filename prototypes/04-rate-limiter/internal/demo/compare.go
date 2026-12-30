package demo

import (
	"math/rand"
	"slices"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/ratelimit"
	"prototypes/04-rate-limiter/internal/skiplist"
)

var epoch = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) // on a window boundary

// burst returns n arrivals spread over `over`, starting at `at`.
func burst(at time.Duration, n int, over time.Duration) []time.Duration {
	out := make([]time.Duration, n)
	for i := range out {
		out[i] = at + over*time.Duration(i)/time.Duration(n)
	}
	return out
}

type traceResult struct {
	Sent, Allowed int
	Peak          int // most requests reaching the backend in any one window
	MaxDelay      time.Duration
	MaxState      int
}

// replay feeds a fresh limiter the arrival times and measures what got through.
func replay(spec domain.Spec, arrivals []time.Duration) (traceResult, error) {
	l, err := ratelimit.New(spec)
	if err != nil {
		return traceResult{}, err
	}
	res := traceResult{Sent: len(arrivals)}
	var reached []time.Duration // when the backend receives each request
	for _, at := range arrivals {
		d := l.Allow(epoch.Add(at))
		res.MaxState = max(res.MaxState, l.Size())
		if d.Allowed {
			res.Allowed++
			reached = append(reached, at+d.Delay)
			res.MaxDelay = max(res.MaxDelay, d.Delay)
		}
	}
	res.Peak = peakPerWindow(reached, spec.Window)
	return res, nil
}

// peakPerWindow slides a window over the timestamps (two pointers).
func peakPerWindow(t []time.Duration, window time.Duration) (peak int) {
	slices.Sort(t)
	start := 0
	for end := range t {
		for t[end]-t[start] >= window {
			start++
		}
		peak = max(peak, end-start+1)
	}
	return peak
}

type accuracyResult struct {
	Approx, Exact int // requests accepted
	Peak          int // worst real count the approximation let into one window
}

// accuracy sends the same random bursty traffic, `load` times the limit on
// average, to a sliding counter and to the exact sliding log.
func accuracy(limit int, window time.Duration, n int, load float64) (accuracyResult, error) {
	var res accuracyResult
	mk := func(alg string) (ratelimit.Limiter, error) {
		return ratelimit.New(domain.Spec{Algorithm: alg, Limit: limit, Window: window})
	}
	approx, err := mk("sliding_counter")
	if err != nil {
		return res, err
	}
	exact, err := mk("sliding_log")
	if err != nil {
		return res, err
	}
	real := skiplist.New() // what the counter really let through
	rng := rand.New(rand.NewSource(7))
	now := epoch
	for i := 0; i < n; i++ {
		now = now.Add(time.Duration(rng.ExpFloat64() * float64(window) / float64(limit) / load))
		if exact.Allow(now).Allowed {
			res.Exact++
		}
		if approx.Allow(now).Allowed {
			res.Approx++
			real.RemoveUpTo(now.Add(-window).UnixNano())
			real.Insert(now.UnixNano())
			res.Peak = max(res.Peak, real.Len())
		}
	}
	return res, nil
}
