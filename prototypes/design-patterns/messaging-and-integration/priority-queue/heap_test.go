package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestHeapPopsInOrder(t *testing.T) {
	h := NewHeap(func(a, b int) bool { return a < b })
	var want []int
	for range 1000 {
		v := rand.IntN(100)
		h.Push(v)
		want = append(want, v)
	}
	slices.Sort(want)
	var got []int
	for h.Len() > 0 {
		v, _ := h.Pop()
		got = append(got, v)
	}
	if !slices.Equal(got, want) {
		t.Fatal("heap order differs from sorted order")
	}
	if _, ok := h.Pop(); ok {
		t.Fatal("pop on empty")
	}
}

func TestPolicies(t *testing.T) {
	fifo, strict := simulate(FIFO, 100), simulate(Strict, 100)
	fast, slow := simulate(Aging(10), 100), simulate(Aging(30), 100)
	if strict.OTPAvg != 0 || strict.PromoUnsent != 20 {
		t.Fatalf("strict must starve promos: %+v", strict)
	}
	if strict.PromoWorst != 100 {
		t.Fatalf("a never-sent promo waited the whole run: %+v", strict)
	}
	if fifo.PromoUnsent+fast.PromoUnsent+slow.PromoUnsent != 0 {
		t.Fatal("FIFO and aging must send every promo")
	}
	if !(slow.OTPAvg < fast.OTPAvg && fast.OTPAvg < fifo.OTPAvg) || slow.PromoWorst <= fast.PromoWorst {
		t.Fatalf("trade-off: fifo=%+v fast=%+v slow=%+v", fifo, fast, slow)
	}
}
