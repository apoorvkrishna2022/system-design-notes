package main

import "testing"

func TestChoreography(t *testing.T) {
	b, ord, inv := wire(1, "bad")
	for _, id := range []string{"bad", "good", "late"} {
		ord.Place(b, id)
		b.Drain()
	}
	want := map[string]string{"bad": "cancelled: payment declined", "good": "confirmed", "late": "cancelled: out of stock"}
	for id, s := range want {
		if ord.Status[id] != s {
			t.Errorf("%s: %q", id, ord.Status[id])
		}
	}
	if inv.Stock != 0 {
		t.Errorf("stock %d", inv.Stock)
	}
}
