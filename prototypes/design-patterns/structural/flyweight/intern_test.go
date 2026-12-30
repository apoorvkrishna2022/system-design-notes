package main

import (
	"sync"
	"testing"
)

func TestSameValueSamePointer(t *testing.T) {
	f := NewFactory()
	got := make([]*Client, 100)
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() { got[i] = f.Get("ua", "os", "r") })
	}
	wg.Wait()
	for _, c := range got {
		if c != got[0] {
			t.Fatal("equal values must share one object")
		}
	}
	if f.Get("ua", "os", "other") == got[0] || f.Len() != 2 {
		t.Fatalf("distinct values must not be shared, len=%d", f.Len())
	}
}

func TestSharingSavesMemory(t *testing.T) {
	const n = 20_000
	fat := heapGrowth(func() any {
		ev := make([]EventFat, n)
		for i := range ev {
			ua, os, r := parse(line(i))
			ev[i] = EventFat{Client: Client{ua, os, r}}
		}
		return ev
	})
	f := NewFactory()
	lean := heapGrowth(func() any {
		ev := make([]Event, n)
		for i := range ev {
			ev[i] = Event{Client: f.Get(parse(line(i)))}
		}
		return ev
	})
	if lean*2 > fat {
		t.Fatalf("expected at least 2x saving: fat=%d lean=%d", fat, lean)
	}
}
