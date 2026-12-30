package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

// PriceSource is the one interface that the real client and every decorator
// implement.
type PriceSource interface {
	Price(ctx context.Context, sku string) (int64, error)
}

// SourceFunc lets a closure be a PriceSource, which keeps decorators short.
type SourceFunc func(ctx context.Context, sku string) (int64, error)

func (f SourceFunc) Price(ctx context.Context, sku string) (int64, error) { return f(ctx, sku) }

// ErrUnavailable is a transient failure: worth retrying.
var ErrUnavailable = errors.New("pricing service unavailable")

// Decorator wraps a source and returns something with the same interface.
type Decorator func(PriceSource) PriceSource

// Wrap applies decorators so that the FIRST one listed is outermost.
func Wrap(s PriceSource, ds ...Decorator) PriceSource {
	for i := len(ds) - 1; i >= 0; i-- {
		s = ds[i](s)
	}
	return s
}

// Retry retries transient errors with exponential backoff and honours ctx.
func Retry(attempts int, base time.Duration) Decorator {
	return func(next PriceSource) PriceSource {
		return SourceFunc(func(ctx context.Context, sku string) (p int64, err error) {
			wait := base
			for i := 1; ; i++ {
				p, err = next.Price(ctx, sku)
				if err == nil || !errors.Is(err, ErrUnavailable) || i >= attempts {
					return p, err
				}
				select {
				case <-ctx.Done():
					return 0, ctx.Err()
				case <-time.After(wait):
				}
				wait *= 2 // production adds random jitter
			}
		})
	}
}

// Cache keeps successful answers for ttl. now is injected so tests do not sleep.
func Cache(ttl time.Duration, now func() time.Time) Decorator {
	type entry struct {
		price   int64
		expires time.Time
	}
	return func(next PriceSource) PriceSource {
		var mu sync.Mutex
		m := map[string]entry{}
		return SourceFunc(func(ctx context.Context, sku string) (int64, error) {
			mu.Lock()
			e, ok := m[sku]
			mu.Unlock()
			if ok && now().Before(e.expires) {
				return e.price, nil
			}
			// Not locked during the call: concurrent misses may both go
			// through (no single-flight here).
			p, err := next.Price(ctx, sku)
			if err != nil {
				return 0, err // errors are never cached
			}
			mu.Lock()
			m[sku] = entry{p, now().Add(ttl)}
			mu.Unlock()
			return p, nil
		})
	}
}

// Stats counts what passes through the layer where it is placed.
type Stats struct {
	mu            sync.Mutex
	Calls, Errors int
}

func (s *Stats) Snapshot() (calls, errs int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Calls, s.Errors
}

// Measure records calls and errors into s.
func Measure(s *Stats) Decorator {
	return func(next PriceSource) PriceSource {
		return SourceFunc(func(ctx context.Context, sku string) (int64, error) {
			p, err := next.Price(ctx, sku)
			s.mu.Lock()
			s.Calls++
			if err != nil {
				s.Errors++
			}
			s.mu.Unlock()
			return p, err
		})
	}
}

// Flaky stands for a remote pricing service that fails every other call.
type Flaky struct {
	mu   sync.Mutex
	Hits int
}

func (f *Flaky) Price(_ context.Context, sku string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Hits++
	if f.Hits%2 == 1 {
		return 0, ErrUnavailable
	}
	return int64(100 * len(sku)), nil
}
