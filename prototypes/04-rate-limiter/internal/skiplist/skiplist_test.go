package skiplist

import (
	"math/rand"
	"slices"
	"testing"
)

func TestMatchesSortedSlice(t *testing.T) {
	l := New()
	var ref []int64
	for i := 0; i < 2000; i++ {
		v := int64(rand.Intn(500))
		l.Insert(v)
		ref = append(ref, v)
		slices.Sort(ref)
		if i%7 == 0 {
			cut := int64(rand.Intn(200))
			l.RemoveUpTo(cut)
			ref = slices.DeleteFunc(ref, func(x int64) bool { return x <= cut })
		}
		lo, _ := l.Min()
		hi, _ := l.Max()
		if l.Len() != len(ref) || len(ref) > 0 && (lo != ref[0] || hi != ref[len(ref)-1]) {
			t.Fatalf("step %d: len %d want %d", i, l.Len(), len(ref))
		}
	}
}
