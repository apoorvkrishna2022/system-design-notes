package main

import (
	"errors"
	"sync"
	"testing"
)

func TestStrategies(t *testing.T) {
	for _, tc := range []struct {
		s    Strategy
		want string
	}{
		{&RoundRobin{}, "abcabca"},
		{&SmoothWeighted{}, "aabacaa"},
		{LeastConnections{}, "abbbbbb"},
	} {
		if got, _ := run(NewBalancer(tc.s, pool()...), 7); got != tc.want {
			t.Errorf("%s: %s want %s", tc.s.Name(), got, tc.want)
		}
	}
}

func TestConcurrentAcquireAndSwap(t *testing.T) {
	lb := NewBalancer(&RoundRobin{}, pool()...)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			_, release, err := lb.Acquire()
			if err != nil {
				t.Error(err)
				return
			}
			release()
			release() // double release must not corrupt the count
		})
		wg.Go(func() { lb.SetStrategy(&SmoothWeighted{}) })
	}
	wg.Wait()
	for _, b := range lb.backends {
		if b.Active != 0 {
			t.Fatal(b.Name, b.Active)
		}
	}
	if _, _, err := NewBalancer(&RoundRobin{}).Acquire(); !errors.Is(err, ErrNoBackends) {
		t.Fatal(err)
	}
}
