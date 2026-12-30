package main

import (
	"sync"
	"testing"
)

func TestNoLossAcrossFailedAndConcurrentFlushes(t *testing.T) {
	d := &db{views: map[string]int{}}
	c := NewCounter(d.save)
	d.down = true
	view(c, 30)
	if c.Flush() == nil {
		t.Fatal("want error")
	}
	d.down = false
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() { // one flusher at a time (flushMu) keeps db access safe
			defer wg.Done()
			view(c, 30)
			if err := c.Flush(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if err := c.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := d.views["video-0"] + d.views["video-1"] + d.views["video-2"]; got != 51*30 {
		t.Fatal(got)
	}
}
