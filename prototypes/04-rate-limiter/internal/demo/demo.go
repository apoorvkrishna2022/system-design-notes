// Package demo is the narrated walk through chapter 4.
package demo

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/gcounter"
	"prototypes/04-rate-limiter/internal/kvstore"
	"prototypes/04-rate-limiter/internal/ratelimit"
	"prototypes/04-rate-limiter/internal/repository"
	"prototypes/04-rate-limiter/internal/service"
	"prototypes/04-rate-limiter/internal/transport"
)

type printer func(format string, args ...any)

// Run executes all scenarios.
func Run(w io.Writer) error {
	say := printer(func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) })
	for _, step := range []func(printer) error{algorithms, race, gateway} {
		if err := step(say); err != nil {
			return err
		}
	}
	say("\n=== 4. Two data centers, limit 100, 400 requests ===")
	say("  count locally, never sync : %d accepted (every DC grants the full quota)", gcounter.Simulate(2, 100, 400, 0))
	for _, every := range []int{160, 120, 20} {
		say("  sync every %3d requests   : %d accepted", every, gcounter.Simulate(2, 100, 400, every))
	}
	say("  sync before every request : %d accepted (but each request pays a cross-region round trip)", gcounter.Simulate(2, 100, 400, 1))
	return nil
}

func algorithms(say printer) error {
	say("=== 1. Same traffic, five algorithms (limit 10 per second) ===")
	traces := []struct {
		name     string
		arrivals []time.Duration
	}{
		{"edge burst: 10 at 0.95s, 10 at 1.00s", append(burst(950*time.Millisecond, 10, 40*time.Millisecond), burst(time.Second, 10, 40*time.Millisecond)...)},
		{"sudden spike: 30 at once", burst(0, 30, time.Millisecond)},
		{"steady overload: 30/s for 5s", burst(0, 150, 5*time.Second)},
	}
	for _, t := range traces {
		say("\n  %s", t.name)
		say("    %-16s %8s %22s %10s %6s", "algorithm", "allowed", "peak to backend in 1s", "max delay", "state")
		for _, alg := range ratelimit.Algorithms {
			r, err := replay(domain.Spec{Algorithm: alg, Limit: 10, Window: time.Second}, t.arrivals)
			if err != nil {
				return err
			}
			say("    %-16s %4d/%-3d %22d %10s %6d", alg, r.Allowed, r.Sent, r.Peak, r.MaxDelay.Round(time.Millisecond), r.MaxState)
		}
	}
	say("\n  fixed_window lets twice the limit through at the edge. leaky_bucket trades delay for a smooth rate.")
	say("\n  sliding_counter (3 numbers) vs exact sliding_log (up to 100 timestamps), 100k random requests, limit 100:")
	for _, load := range []float64{0.7, 1.2} {
		r, err := accuracy(100, time.Minute, 100000, load)
		if err != nil {
			return err
		}
		say("    traffic at %.0f%% of the limit: accepted %d vs %d (%+.2f%%), worst real count in a window %d",
			100*load, r.Approx, r.Exact, 100*float64(r.Approx-r.Exact)/float64(r.Exact), r.Peak)
	}
	return nil
}

func race(say printer) error {
	say("\n=== 2. 5 gateway instances share one counter: 150 concurrent requests, limit 50 ===")
	say("    %-20s %8s %12s %10s", "strategy", "allowed", "store calls", "time")
	strategies := []struct {
		name string
		repo func(*kvstore.Client) repository.CounterRepository
	}{
		{"naive GET then SET", func(c *kvstore.Client) repository.CounterRepository { return repository.Naive{Client: c} }},
		{"lock + GET/SET", func(c *kvstore.Client) repository.CounterRepository { return repository.Locked{Client: c} }},
		{"atomic INCR", func(c *kvstore.Client) repository.CounterRepository { return repository.Incr{Client: c} }},
		{"atomic script", func(c *kvstore.Client) repository.CounterRepository { return repository.Script{Client: c} }},
	}
	for _, s := range strategies {
		store, err := kvstore.Start("127.0.0.1:0", time.Millisecond)
		if err != nil {
			return err
		}
		var gateways []repository.CounterRepository
		for i := 0; i < 5; i++ {
			gateways = append(gateways, s.repo(kvstore.NewClient(store.Addr())))
		}
		allowed, took, err := hammer(gateways, 150, 50)
		calls := store.Commands()
		store.Close()
		if err != nil {
			return err
		}
		say("    %-20s %8d %12d %10s", s.name, allowed, calls, took.Round(time.Millisecond))
	}
	say("  The naive version over-admits. A lock is correct but slow. One atomic operation is correct and cheap.")
	return nil
}

// hammer fires `requests` at once, spread over the gateways.
func hammer(gateways []repository.CounterRepository, requests, limit int) (int, time.Duration, error) {
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		allowed  int
		firstErr error
	)
	start := time.Now()
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := gateways[i%len(gateways)].Allow("user:42", limit)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = err
			}
			if ok {
				allowed++
			}
		}()
	}
	wg.Wait()
	return allowed, time.Since(start), firstErr
}

func call(g http.Handler, path, apiKey string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("X-API-Key", apiKey)
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

// concurrent sends n requests at once and tallies the status codes.
func concurrent(g http.Handler, n int, path string, key func(int) string) map[int]int {
	codes := map[int]int{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := call(g, path, key(i)).Code
			mu.Lock()
			codes[c]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return codes
}

func gateway(say printer) error {
	say("\n=== 3. The gateway with its rule file ===")
	rules, err := repository.NewRules([]byte(repository.DefaultRules))
	if err != nil {
		return err
	}
	store, err := kvstore.Start("127.0.0.1:0", 0)
	if err != nil {
		return err
	}
	defer store.Close()
	newGateway := func() *transport.Gateway {
		limits := &repository.Remote{Client: kvstore.NewClient(store.Addr())}
		return &transport.Gateway{Service: service.New(limits, rules), Next: http.HandlerFunc(transport.Backend)}
	}
	a, b := newGateway(), newGateway()

	say("  charges: token bucket, 5/s, burst 10. 12 calls alternating between gateways A and B:")
	for i := 1; i <= 12; i++ {
		rec := call([]*transport.Gateway{a, b}[i%2], "/v1/charges", "alice")
		if i <= 2 || i >= 9 {
			say("    #%-2d -> %d  remaining=%s retry-after=%q", i, rec.Code,
				rec.Header().Get("X-RateLimit-Remaining"), rec.Header().Get("Retry-After"))
		}
	}
	say("  bob is unaffected by alice: %d", call(a, "/v1/charges", "bob").Code)

	before := store.Commands()
	for i := 0; i < 500; i++ {
		call(a, "/v1/charges", "alice")
	}
	say("  alice floods 500 more: only %d store calls, %d rejected from gateway A's local block cache",
		store.Commands()-before, a.Service.Stats.LocalRejects.Load())

	codes := concurrent(a, 8, "/v1/report?work=50ms", func(int) string { return "carol" })
	say("  concurrency cap 5: carol runs 8 slow requests at once -> %d OK, %d rejected (429)", codes[200], codes[429])

	done := make(chan map[int]int)
	go func() {
		done <- concurrent(a, 30, "/v1/report?work=200ms", func(i int) string { return fmt.Sprint("user", i) })
	}()
	time.Sleep(60 * time.Millisecond)
	charge := call(a, "/v1/charges", "dave").Code
	reports := <-done
	say("  load shedder (capacity 20, half reserved): 30 reports -> %d OK, %d shed (503); a charge meanwhile -> %d",
		reports[200], reports[503], charge)

	start := time.Now()
	for i := 0; i < 3; i++ {
		call(a, "/v1/export", "erin")
	}
	say("  export uses the leaky bucket (10/s): 3 back-to-back calls took %s", time.Since(start).Round(10*time.Millisecond))

	say("  the store crashes...")
	store.Close()
	say("    /v1/orders -> %d (fail open: API stays up, unprotected)", call(a, "/v1/orders", "frank").Code)
	say("    /login     -> %d (fail_closed rule: no unlimited password guessing)", call(a, "/login", "frank").Code)
	s := &a.Service.Stats
	say("  gateway A counters: allowed=%d limited=%d shed=%d failed-open=%d failed-closed=%d",
		s.Allowed.Load(), s.Limited.Load(), s.Shed.Load(), s.FailedOpen.Load(), s.FailedClosed.Load())
	return nil
}
