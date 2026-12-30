package bloom

import (
	"fmt"
	"testing"
)

func TestNoFalseNegatives(t *testing.T) {
	b := New(10000, 0.01)
	for i := 0; i < 10000; i++ {
		b.Add(fmt.Sprint("in", i))
	}
	fp := 0
	for i := 0; i < 10000; i++ {
		if !b.MayContain(fmt.Sprint("in", i)) {
			t.Fatal("false negative")
		}
		if b.MayContain(fmt.Sprint("out", i)) {
			fp++
		}
	}
	if fp > 300 {
		t.Fatalf("false positive rate too high: %d/10000", fp)
	}
}
