package main

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestLeaseAndFailover(t *testing.T) {
	now := time.Unix(0, 0)
	r := NewRegistry(time.Second, func() time.Time { return now })
	r.Heartbeat("s", "a")
	r.Heartbeat("s", "b")
	c := &Client{Registry: r, Dial: func(a string) error {
		if a == "a" {
			return errors.New("down")
		}
		return nil
	}}
	for range 4 {
		if got, err := c.Call("s"); got != "b" || err != nil {
			t.Fatal(got, err)
		}
	}
	now = now.Add(500 * time.Millisecond)
	r.Heartbeat("s", "b")
	now = now.Add(600 * time.Millisecond)
	if got := r.Lookup("s"); !slices.Equal(got, []string{"b"}) {
		t.Fatal(got)
	}
	r.Deregister("s", "b")
	if _, err := c.Call("s"); !errors.Is(err, ErrNoInstance) {
		t.Fatal(err)
	}
}

// Another caller advancing the shared round-robin counter between two attempts
// must not make a call retry the dead instance and miss the healthy one.
func TestConcurrentCallersStillReachHealthyInstance(t *testing.T) {
	r := NewRegistry(time.Minute, time.Now)
	r.Heartbeat("s", "a")
	r.Heartbeat("s", "b")
	c := &Client{Registry: r}
	nested := false
	c.Dial = func(addr string) error {
		if addr == "b" {
			return nil
		}
		if !nested { // a second call runs while the first is dialling "a"
			nested = true
			c.Call("s")
		}
		return errors.New("down")
	}
	if got, err := c.Call("s"); got != "b" || err != nil {
		t.Fatal(got, err)
	}
}
