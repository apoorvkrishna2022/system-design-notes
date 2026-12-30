package domain

import (
	"slices"
	"testing"
)

func TestCompare(t *testing.T) {
	d2, d3, d4 := VClock{"x": 2}, VClock{"x": 2, "y": 1}, VClock{"x": 2, "z": 1}
	for _, c := range []struct {
		a, b VClock
		want Order
	}{{d2, d3, Before}, {d3, d2, After}, {d3, d4, Concurrent}, {d3, d3, Equal}, {nil, d2, Before}} {
		if got := c.a.Compare(c.b); got != c.want {
			t.Fatalf("%v vs %v: %v", c.a, c.b, got)
		}
	}
}

func TestReconcile(t *testing.T) {
	a := Version{Value: "a", Dot: Dot{"n1", 1}}
	// Two writers who both read a, going through the same server.
	b := Version{Value: "b", Past: a.Clock(), Dot: Dot{"n1", 2}}
	c := Version{Value: "c", Past: a.Clock(), Dot: Dot{"n1", 3}}
	got := Reconcile([]Version{a, b}, []Version{c, b})
	if !slices.Equal(Values(got), []string{"b", "c"}) {
		t.Fatal("want siblings b and c, got", Values(got))
	}
	if !slices.Equal(Values(Reconcile([]Version{c}, []Version{b, a})), Values(got)) {
		t.Fatal("reconcile must not depend on order")
	}
	merged := Version{Value: "bc", Past: ContextOf(got), Dot: Dot{"n2", 1}}
	if v := Values(Reconcile(got, []Version{merged})); !slices.Equal(v, []string{"bc"}) {
		t.Fatal("merge must replace siblings", v)
	}
}
