package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

var errBoom = errors.New("boom")

func fail() error { return errBoom }
func ok() error   { return nil }

func TestLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(4, 2, 2, time.Second)
		_ = b.Do(fail)
		_ = b.Do(ok)
		_ = b.Do(fail)
		if b.State() != Open {
			t.Fatalf("state=%v want open", b.State())
		}
		called := false
		if err := b.Do(func() error { called = true; return nil }); !errors.Is(err, ErrOpen) || called {
			t.Fatal("open circuit must not call the dependency")
		}
		time.Sleep(time.Second)
		_ = b.Do(fail)
		if b.State() != Open {
			t.Fatal("failed probe must reopen")
		}
		time.Sleep(time.Second)
		_ = b.Do(ok)
		if b.State() != HalfOpen {
			t.Fatal("needs both probes")
		}
		_ = b.Do(ok)
		if b.State() != Closed {
			t.Fatal("should be closed")
		}
	})
}

func TestOldFailuresLeaveWindow(t *testing.T) {
	b := New(3, 2, 1, time.Second)
	for _, op := range []func() error{fail, ok, ok, fail, ok, ok, fail} {
		_ = b.Do(op)
	}
	if b.State() != Closed {
		t.Fatal("failures far apart must not trip")
	}
}

func TestPanicCountsAsFailure(t *testing.T) {
	b := New(2, 1, 1, time.Second)
	func() {
		defer func() { _ = recover() }()
		_ = b.Do(func() error { panic("x") })
	}()
	if b.State() != Open {
		t.Fatal("panic not recorded")
	}
}

func TestHalfOpenLimitsProbes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(2, 1, 1, time.Second)
		_ = b.Do(fail)
		time.Sleep(time.Second)
		_ = b.Do(func() error { // the only probe, still in flight
			if err := b.Do(ok); !errors.Is(err, ErrOpen) {
				t.Errorf("second call during the probe: %v", err)
			}
			return nil
		})
	})
}

func TestSlowCallFromEarlierStateIsIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(2, 1, 2, time.Second)
		_ = b.Do(func() error { // started while closed, finishes while half-open
			_ = b.Do(fail)
			time.Sleep(time.Second)
			return b.Do(ok) // probe 1 of 2
		})
		if b.State() != HalfOpen {
			t.Fatal("an old success was counted as a probe:", b.State())
		}
	})
}
