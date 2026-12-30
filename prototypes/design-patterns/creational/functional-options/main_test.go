package main

import (
	"slices"
	"testing"
	"time"
)

func TestBackoffDoubles(t *testing.T) {
	var slept []time.Duration
	c, err := NewClient(flaky(3), WithRetries(3, time.Millisecond),
		WithSleep(func(d time.Duration) { slept = append(slept, d) }))
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Get("/x")
	want := []time.Duration{time.Millisecond, 2 * time.Millisecond, 4 * time.Millisecond}
	if s != 200 || err != nil || !slices.Equal(slept, want) {
		t.Fatal(s, err, slept)
	}
}

func TestDefaultsZeroAndValidation(t *testing.T) {
	c, _ := NewClient(flaky(0))
	if c.retries != 3 || c.timeout != 2*time.Second {
		t.Fatal("defaults")
	}
	c, _ = NewClient(flaky(1), WithRetries(0, 0))
	if _, err := c.Get("/x"); err == nil {
		t.Fatal("zero retries not honoured")
	}
	if _, err := NewClient(flaky(0), WithTimeout(0)); err == nil {
		t.Fatal("expected validation error")
	}
}
