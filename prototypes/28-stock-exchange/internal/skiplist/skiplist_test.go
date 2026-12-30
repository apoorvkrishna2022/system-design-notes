package skiplist

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestAgainstSortedSlice(t *testing.T) {
	l, rng := New[int64](), rand.New(rand.NewPCG(1, 2))
	ref := map[int64]bool{}
	for range 5000 {
		k := rng.Int64N(500) - 250
		if rng.IntN(3) == 0 {
			l.Delete(k)
			delete(ref, k)
		} else {
			l.Set(k, k)
			ref[k] = true
		}
	}
	var got, want []int64
	l.Ascend(func(v int64) bool { got = append(got, v); return true })
	for k := range ref {
		want = append(want, k)
	}
	slices.Sort(want)
	if !slices.Equal(got, want) || l.Len() != len(want) {
		t.Fatal(len(got), len(want))
	}
}
