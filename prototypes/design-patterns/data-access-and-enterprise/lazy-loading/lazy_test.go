package main

import (
	"errors"
	"sync"
	"testing"
)

func TestLoadsOnceUnderConcurrency(t *testing.T) {
	db := &ReviewDB{}
	p := ListProducts(db, 1)[0]
	if db.Queries.Load() != 0 {
		t.Fatal("loaded eagerly")
	}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { p.Reviews.Get() })
	}
	wg.Wait()
	if db.Queries.Load() != 1 {
		t.Fatal(db.Queries.Load())
	}
}

func TestErrorIsRetried(t *testing.T) {
	calls := 0
	l := NewLazy(func() (int, error) {
		calls++
		if calls == 1 {
			return 0, errors.New("timeout")
		}
		return 7, nil
	})
	if _, err := l.Get(); err == nil {
		t.Fatal("want error")
	}
	if v, err := l.Get(); v != 7 || err != nil {
		t.Fatal(v, err)
	}
}
