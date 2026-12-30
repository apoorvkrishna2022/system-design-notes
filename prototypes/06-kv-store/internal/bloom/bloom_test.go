package bloom

import (
	"fmt"
	"testing"
)

func TestNoFalseNegativesFewFalsePositives(t *testing.T) {
	f := New(1000)
	for i := range 1000 {
		f.Add(fmt.Sprint("in", i))
	}
	fp := 0
	for i := range 10000 {
		if i < 1000 && !f.MayContain(fmt.Sprint("in", i)) {
			t.Fatal("false negative")
		}
		if f.MayContain(fmt.Sprint("out", i)) {
			fp++
		}
	}
	if fp > 300 {
		t.Fatalf("false positives: %d of 10000", fp)
	}
}
