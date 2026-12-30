package merkle

import (
	"slices"
	"strconv"
	"testing"
)

func TestDiffFindsOnlyChangedBuckets(t *testing.T) {
	a, b := map[string][]byte{}, map[string][]byte{}
	for i := range 1000 {
		k := strconv.Itoa(i)
		a[k], b[k] = []byte("v"), []byte("v")
	}
	if d, n := Diff(Build(a), Build(b)); len(d) != 0 || n != 1 {
		t.Fatal("equal data needs one comparison", d, n)
	}
	b["7"] = []byte("changed")
	delete(b, "900")
	d, n := Diff(Build(a), Build(b))
	want := []int{Bucket("7"), Bucket("900")}
	slices.Sort(want)
	if !slices.Equal(d, slices.Compact(want)) || n >= Buckets {
		t.Fatal(d, want, n)
	}
}
