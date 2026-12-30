package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestReadThrough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reads := 0
		c := New(store(&reads), time.Minute, time.Second)
		hammer(c.Get)
		if reads != 2 {
			t.Fatal(reads)
		}
		time.Sleep(2 * time.Second)
		if _, err := c.Get("nope"); !errors.Is(err, ErrNotFound) || reads != 3 {
			t.Fatal("negative entry should expire sooner", err, reads)
		}
		if v, _ := c.Get("go"); v == "" || reads != 3 {
			t.Fatal("positive entry expired too early")
		}
	})
}
