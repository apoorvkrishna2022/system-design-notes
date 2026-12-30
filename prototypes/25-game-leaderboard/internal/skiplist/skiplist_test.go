package skiplist

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Compare against a sorted slice through thousands of random inserts/deletes,
// which exercises every span update.
func TestMatchesSortedSlice(t *testing.T) {
	l := New()
	var ref []Key
	r := rand.New(rand.NewPCG(5, 5))
	find := func(k Key) (int, bool) {
		return slices.BinarySearchFunc(ref, k, func(a, b Key) int {
			if a.Before(b) {
				return -1
			}
			if b.Before(a) {
				return 1
			}
			return 0
		})
	}
	for step := range 20000 {
		k := Key{Score: int64(r.IntN(50)), Seq: int64(r.IntN(20)), User: string(rune('a' + r.IntN(26)))}
		i, found := find(k)
		switch {
		case found:
			if !l.Delete(k) {
				t.Fatal("delete failed")
			}
			ref = slices.Delete(ref, i, i+1)
		default:
			if l.Delete(k) {
				t.Fatal("deleted a missing key")
			}
			l.Insert(k)
			ref = slices.Insert(ref, i, k)
		}
		if step%97 == 0 && len(ref) > 0 {
			j := r.IntN(len(ref))
			if n, _ := l.CountBefore(ref[j]); n != j || l.Len() != len(ref) {
				t.Fatal("rank", n, j)
			}
			if got := l.Range(j+1, 5); !slices.Equal(got, ref[j:min(j+5, len(ref))]) {
				t.Fatal("range at", j, got)
			}
		}
	}
}
