package btree

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestRangeAfterManySplitsAndDeletes(t *testing.T) {
	bt := New()
	col := func(i int) string { return fmt.Sprintf("%03d", i) }
	for _, i := range rand.New(rand.NewPCG(1, 1)).Perm(20000) {
		bt.Insert(col(i%100), i)
	}
	for i := 0; i < 20000; i += 2 {
		if !bt.Delete(col(i%100), i) {
			t.Fatal("delete failed", i)
		}
	}
	got := 0
	bt.Range(col(10), col(20), func(int) { got++ })
	if got != 1000 { // odd ids with i%100 in [10,20): 5 per hundred * 200
		t.Fatal(got)
	}
}
