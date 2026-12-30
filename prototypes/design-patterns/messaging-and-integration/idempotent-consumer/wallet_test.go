package main

import (
	"sync"
	"testing"
)

func TestApplyOnce(t *testing.T) {
	w := NewWallet()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { w.Apply(TopUp{"a", 5}) })
	}
	wg.Wait()
	w.Apply(TopUp{"b", 5})
	if w.Balance() != 10 {
		t.Fatal(w.Balance())
	}
}

func TestTwoStepVersionDoubleAppliesAfterCrash(t *testing.T) {
	w := NewWallet()
	w.ApplyTwoSteps(TopUp{"a", 5}, true)
	w.ApplyTwoSteps(TopUp{"a", 5}, false)
	if w.Balance() != 10 {
		t.Fatal("the demonstration of the bug no longer reproduces")
	}
}
