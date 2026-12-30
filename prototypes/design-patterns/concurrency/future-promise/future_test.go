package main

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestResolveOnceManyReaders(t *testing.T) {
	p, f := NewPromise[int]()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if v, _ := f.Get(context.Background()); v != 7 {
				t.Errorf("got %d", v)
			}
		})
	}
	if !p.Resolve(7, nil) || p.Resolve(8, nil) {
		t.Fatal("only the first resolve may win")
	}
	wg.Wait()
}

func TestCancelPanicAndErrorPropagation(t *testing.T) {
	_, never := NewPromise[int]()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := never.Get(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	bad := Async(func() (int, error) { panic("x") })
	next := Then(bad, func(int) (int, error) { t.Error("must not run"); return 0, nil })
	if _, err := next.Get(context.Background()); err == nil {
		t.Fatal("want error")
	}
}
