package main

import "testing"

func TestRouting(t *testing.T) {
	old := func(int, string) string { return "old" }
	neu := func(int, string) string { return "new" }
	f := NewFacade()
	f.Set("/a", Route{Legacy: old, Modern: neu, Percent: 10})
	if f.Handle(9, "/a") != "new" || f.Handle(10, "/a") != "old" || f.Handle(109, "/a") != "new" {
		t.Fatal("bucketing")
	}
	f.Set("/a", Route{Legacy: old, Modern: neu, Shadow: true})
	if f.Handle(1, "/a") != "old" || len(f.Mismatches) != 1 {
		t.Fatal("shadow")
	}
	if f.Handle(1, "/b") != "404" {
		t.Fatal("unknown route")
	}
}
