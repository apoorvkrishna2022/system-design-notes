package bloom

import (
	"fmt"
	"testing"
)

func TestNoFalseNegatives(t *testing.T) {
	f := New(5000, 0.01)
	for i := 0; i < 5000; i++ {
		f.Add(fmt.Sprint("in", i))
	}
	fp := 0
	for i := 0; i < 5000; i++ {
		if !f.MayContain(fmt.Sprint("in", i)) {
			t.Fatal("false negative")
		}
		if f.MayContain(fmt.Sprint("out", i)) {
			fp++
		}
	}
	if fp > 150 {
		t.Fatal("false positives:", fp)
	}
}
