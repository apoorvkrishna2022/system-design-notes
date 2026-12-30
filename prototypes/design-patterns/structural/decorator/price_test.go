package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestRetry(t *testing.T) {
	hits := 0
	down := SourceFunc(func(context.Context, string) (int64, error) { hits++; return 0, ErrUnavailable })
	if _, err := Wrap(down, Retry(3, time.Microsecond)).Price(context.Background(), "a"); !errors.Is(err, ErrUnavailable) || hits != 3 {
		t.Fatalf("err=%v hits=%d", err, hits)
	}
	permanent := errors.New("no such sku")
	hits = 0
	bad := SourceFunc(func(context.Context, string) (int64, error) { hits++; return 0, permanent })
	if _, err := Wrap(bad, Retry(3, time.Microsecond)).Price(context.Background(), "a"); !errors.Is(err, permanent) || hits != 1 {
		t.Fatalf("permanent errors must not be retried: hits=%d", hits)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Wrap(down, Retry(3, time.Hour)).Price(ctx, "a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestCacheExpiryAndErrors(t *testing.T) {
	now := time.Unix(0, 0)
	remote := &Flaky{}
	src := Wrap(remote, Cache(time.Second, func() time.Time { return now }))
	ctx := context.Background()
	src.Price(ctx, "a") // fails, must not be cached
	src.Price(ctx, "a") // succeeds
	src.Price(ctx, "a") // cached
	if remote.Hits != 2 {
		t.Fatalf("hits=%d want 2", remote.Hits)
	}
	now = now.Add(2 * time.Second)
	src.Price(ctx, "a")
	if remote.Hits != 3 {
		t.Fatalf("expired entry not refetched, hits=%d", remote.Hits)
	}
}

func TestConcurrentStack(t *testing.T) {
	var s Stats
	src := Wrap(&Flaky{}, Measure(&s), Cache(time.Minute, time.Now), Retry(50, time.Microsecond))
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { src.Price(context.Background(), "tea") })
	}
	wg.Wait()
	if c, _ := s.Snapshot(); c != 50 {
		t.Fatalf("calls=%d", c)
	}
}
