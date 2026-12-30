package main

import (
	"sync"
	"testing"
)

func TestViewStaysConsistentWhileBuilding(t *testing.T) {
	r := &SalesRepository{}
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { r.Insert(Sale{Product: "p", Qty: 1, PriceP: 2}) })
	}
	v := r.Materialize()
	wg.Wait()
	want, _ := r.ComputeStats()
	if v.Get("p") != want["p"] || want["p"] != (Stat{200, 400}) {
		t.Fatal(v.Get("p"), want)
	}
}
