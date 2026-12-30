package main

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestRepliesReachTheRightCaller(t *testing.T) {
	req, rep := make(chan Request), make(chan Reply)
	go inventory(req, rep, 10)
	c, done := NewClient(req, rep)
	var wg sync.WaitGroup
	for i := range 200 {
		sku := []string{"keyboard", "mouse", "monitor", "dock"}[i%4]
		wg.Go(func() {
			r, err := c.Call(context.Background(), sku)
			if err != nil || r.SKU != sku || r.Stock != stock[sku] {
				t.Errorf("asked %s got %+v %v", sku, r, err)
			}
		})
	}
	wg.Wait()
	close(req)
	<-done
}

func TestCancelledCallLeavesNoPendingEntry(t *testing.T) {
	req, rep := make(chan Request, 1), make(chan Reply)
	c, done := NewClient(req, rep)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-req
		cancel()
		rep <- Reply{CorrelationID: "unknown"}
		close(rep)
	}()
	_, err := c.Call(ctx, "dock")
	<-done
	if !errors.Is(err, context.Canceled) || len(c.pending) != 0 || c.Orphans() != 1 {
		t.Fatalf("err=%v pending=%d orphans=%d", err, len(c.pending), c.Orphans())
	}
}
