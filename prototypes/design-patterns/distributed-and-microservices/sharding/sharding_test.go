package main

import (
	"fmt"
	"testing"
)

func TestReshardKeepsDataAndMovesLittle(t *testing.T) {
	d := NewDirectory(1024, 4)
	s := load(d, 4)
	moved := s.Reshard(d.AddShard(), 5)
	if moved < users/8 || moved > users/3 || s.Total() != users {
		t.Fatal(moved, s.Total())
	}
	for i := range users {
		if s.Get(fmt.Sprintf("user%05d", i)) != 1 {
			t.Fatal("lost row", i)
		}
	}
	for _, n := range s.Sizes() {
		if n < 1500 || n > 2500 {
			t.Fatal(s.Sizes())
		}
	}
	m := load(Modulo{4}, 4)
	if moved := m.Reshard(Modulo{5}, 5); moved < users*7/10 {
		t.Fatal(moved)
	}
}

func TestRangeBoundaries(t *testing.T) {
	r := Range{[]string{"g", "p"}}
	for k, want := range map[string]int{"a": 0, "g": 1, "h": 1, "p": 2, "z": 2} {
		if r.Shard(k) != want {
			t.Error(k, r.Shard(k))
		}
	}
}
