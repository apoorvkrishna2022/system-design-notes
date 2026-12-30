package gcounter

import "testing"

func TestSyncBoundsOvershoot(t *testing.T) {
	never, rarely, always := Simulate(2, 100, 400, 0), Simulate(2, 100, 400, 50), Simulate(2, 100, 400, 1)
	if never != 200 || always != 100 || rarely < always || rarely >= never {
		t.Fatal(never, rarely, always)
	}
}

func TestMergeIsIdempotent(t *testing.T) {
	c := New(2)
	c[0].Inc()
	c[1].Merge(c[0])
	c[1].Merge(c[0])
	if c[1].Total() != 1 {
		t.Fatal(c[1].Total())
	}
}
