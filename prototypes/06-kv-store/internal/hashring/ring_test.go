package hashring

import (
	"slices"
	"strconv"
	"testing"
)

func TestPreferenceSpansZonesAndCoversAllNodes(t *testing.T) {
	r := New(32)
	for i := range 6 {
		r.Add("n"+strconv.Itoa(i), "z"+strconv.Itoa(i%3))
	}
	for i := range 500 {
		home, fallback := r.Preference("key"+strconv.Itoa(i), 3)
		zones := map[string]bool{}
		for _, n := range home {
			zones[r.zone[n]] = true
		}
		if len(zones) != 3 || len(fallback) != 3 {
			t.Fatal(home, fallback)
		}
		all := slices.Sorted(slices.Values(append(home, fallback...)))
		if len(slices.Compact(all)) != 6 {
			t.Fatal("duplicate node", all)
		}
	}
}
