package idgen

import "testing"

func TestIdsStrictlyIncrease(t *testing.T) {
	g := New(1)
	var last uint64
	for range 20000 { // more than 4096 in a millisecond
		id := g.Next()
		if id <= last {
			t.Fatal("not increasing")
		}
		last = id
	}
}
