package main

import (
	"errors"
	"testing"
)

func TestOrderAndDegradedFlag(t *testing.T) {
	r := &recommender{lastGood: map[string][]string{}}
	check := func(user, from string, degraded bool) {
		t.Helper()
		res, err := First(t.Context(), r.sources(user)...)
		if err != nil || res.From != from || res.Degraded != degraded {
			t.Fatalf("got %+v, %v", res, err)
		}
	}
	check("a", "live", false)
	r.down = true
	check("a", "last-good cache", true)
	check("b", "static bestsellers", true)
	if _, err := First(t.Context(), r.sources("b")[:2]...); !errors.Is(err, errDown) {
		t.Fatalf("all sources failed should report causes, got %v", err)
	}
}
