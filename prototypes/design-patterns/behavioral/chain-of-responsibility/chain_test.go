package main

import (
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func TestChainOrderAndShortCircuit(t *testing.T) {
	var path []string
	h := Chain(charge,
		Trace("auth", &path, Authenticate(tokens)),
		Trace("validate", &path, Validate),
	)
	if _, err := h(Request{"bad", 1}); !errors.Is(err, ErrUnauthorized) || !slices.Equal(path, []string{"auth"}) {
		t.Fatalf("err=%v path=%v", err, path)
	}
	path = nil
	if _, err := h(Request{"tok_shop", 1}); err != nil || !slices.Equal(path, []string{"auth", "validate"}) {
		t.Fatalf("err=%v path=%v", err, path)
	}
}

func TestRateLimitAndFraud(t *testing.T) {
	h := Chain(charge, RateLimit(1), FraudCheck(10))
	if _, err := h(Request{"a", 11}); !errors.Is(err, ErrFraud) {
		t.Fatal(err)
	}
	if _, err := h(Request{"a", 1}); !errors.Is(err, ErrRateLimited) {
		t.Fatal(err)
	}
}

// Run with -race: an API chain is called from many requests at once.
func TestRateLimitConcurrent(t *testing.T) {
	h := Chain(charge, RateLimit(10))
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if _, err := h(Request{Token: "t", Amount: 1}); err == nil {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 10 {
		t.Fatal("allowed", allowed.Load())
	}
}
