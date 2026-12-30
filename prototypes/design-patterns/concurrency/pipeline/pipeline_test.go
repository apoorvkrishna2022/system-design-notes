package main

import (
	"context"
	"sync"
	"testing"
)

func TestSettlement(t *testing.T) {
	var wg sync.WaitGroup
	lines := []string{"a,100,USD", "bad", "b,-5,USD", "c,200,EUR", "d,100,XXX"}
	var got []Payment
	for p := range Settlement(context.Background(), &wg, lines) {
		got = append(got, p)
	}
	if len(got) != 2 || got[0].Cents != 100 || got[1].Cents != 220 {
		t.Fatalf("got %+v", got)
	}
}

func TestCancelStopsAllStages(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	out := Settlement(ctx, &wg, sample(1000))
	<-out
	cancel()
	wg.Wait() // hangs (and fails by timeout) if any stage leaks
}
