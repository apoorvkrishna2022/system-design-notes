package main

import "testing"

func TestLazyLoadsOnce(t *testing.T) {
	loads.Store(0)
	if d := hammer(100, new(Lazy).Get); d != 1 || loads.Load() != 1 {
		t.Fatal(d, loads.Load())
	}
}

func TestRacyLoadsManyTimes(t *testing.T) {
	loads.Store(0)
	if d := hammer(10, newRacy(10).Get); d != 10 || loads.Load() != 10 {
		t.Fatal(d, loads.Load())
	}
}

func TestOnceMarksDoneEvenOnPanic(t *testing.T) {
	var o Once
	func() {
		defer func() { _ = recover() }()
		o.Do(func() { panic("boom") })
	}()
	o.Do(func() { t.Fatal("ran twice") }) // same contract as sync.Once
}
