package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestStaleWhileRevalidate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		loads, fail := 0, false
		c := New(func(string) (string, error) {
			time.Sleep(time.Second)
			loads++
			if fail {
				return "", errors.New("down")
			}
			return string(rune('a' + loads - 1)), nil
		}, time.Minute, time.Hour)
		get := func(want string, wait time.Duration) {
			t.Helper()
			start := time.Now()
			v, err := c.Get("k")
			if v != want || err != nil || time.Since(start) != wait {
				t.Fatalf("got %q %v after %v", v, err, time.Since(start))
			}
		}
		get("a", time.Second)
		time.Sleep(2 * time.Minute)
		for range 10 {
			get("a", 0) // many stale reads start only one refresh
		}
		time.Sleep(2 * time.Second)
		get("b", 0)
		if loads != 2 {
			t.Fatal(loads)
		}
		fail = true
		time.Sleep(2 * time.Minute)
		get("b", 0)
		time.Sleep(2 * time.Second)
		get("b", 0) // refresh failed, stale value survives
		time.Sleep(2 * time.Second)
	})
}
