package hashring

import (
	"slices"
	"strconv"
	"testing"
)

func keys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "user:" + strconv.Itoa(i)
	}
	return out
}

func assign(r Router, ks []string) []string {
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = r.Lookup(k)
	}
	return out
}

func five(r Router) Router {
	for i := range 5 {
		r.Add("cache-"+strconv.Itoa(i), 1)
	}
	return r
}

func TestOnlyAffectedKeysMove(t *testing.T) {
	ks := keys(20_000)
	for name, r := range map[string]Router{"ring": NewRing(100, nil), "rendezvous": &Rendezvous{}} {
		five(r)
		before := assign(r, ks)
		r.Add("new", 1)
		for i, n := range assign(r, ks) {
			if n != before[i] && n != "new" {
				t.Fatalf("%s: moved between old nodes %s -> %s", name, before[i], n)
			}
		}
		r.Remove("new")
		if !slices.Equal(before, assign(r, ks)) {
			t.Fatalf("%s: add then remove must be a no-op", name)
		}
		r.Remove("cache-2")
		for i, n := range assign(r, ks) {
			if before[i] != "cache-2" && n != before[i] {
				t.Fatalf("%s: a key moved although its node survived", name)
			}
		}
	}
}

func TestModuloMovesMostKeys(t *testing.T) {
	ks := keys(20_000)
	r := five(&Modulo{})
	before := assign(r, ks)
	r.Add("new", 1)
	moved := 0
	for i, n := range assign(r, ks) {
		if n != before[i] {
			moved++
		}
	}
	if moved < len(ks)*7/10 {
		t.Fatalf("moved only %d", moved)
	}
}

func TestWrapOwnershipAndSuccessors(t *testing.T) {
	r := NewRing(500, nil)
	five(r)
	if last := r.points[len(r.points)-1].Pos; last < ^uint32(0) && r.search(last+1) != 0 {
		t.Fatal("expected wrap to 0")
	}
	total := 0.0
	for _, s := range r.Ownership() {
		total += s
		if s < 0.15 || s > 0.25 {
			t.Fatalf("unbalanced share %v", s)
		}
	}
	if total < 0.999999 || total > 1.000001 {
		t.Fatalf("shares sum to %v", total)
	}
	if s := r.Successors("k", 10); len(s) != 5 {
		t.Fatalf("successors must be distinct physical nodes: %v", s)
	}
	if NewRing(1, nil).Lookup("x") != "" {
		t.Fatal("empty ring must return empty")
	}
}
