package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestCoalesces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		stampede(func() (string, error) { v, _, err := g.Do("k", query); return v, err })
		if queries.Load() != 1 {
			t.Fatal(queries.Load())
		}
		_, shared, _ := g.Do("k", query) // finished calls are not cached
		if shared || queries.Load() != 2 {
			t.Fatal("result was cached")
		}
	})
}

func TestPanicReleasesWaiters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		go func() {
			defer func() { _ = recover() }()
			_, _, _ = g.Do("k", func() (string, error) { time.Sleep(time.Second); panic("boom") })
		}()
		synctest.Wait()
		_, shared, err := g.Do("k", query)
		if !shared || err == nil {
			t.Fatal(shared, err)
		}
	})
}
