package ring

import (
	"runtime"
	"testing"
)

func TestSPSCOrderAndFull(t *testing.T) {
	r := New[int](3)
	for i := range 8 {
		r.Push(i)
	}
	if r.Push(9) {
		t.Fatal("pushed into a full ring")
	}
	for i := range 8 {
		if v, ok := r.Pop(); !ok || v != i {
			t.Fatal(v, ok)
		}
	}
	const n = 20000
	go func() {
		for i := range n {
			for !r.Push(i) {
				runtime.Gosched()
			}
		}
	}()
	for i := 0; i < n; {
		if v, ok := r.Pop(); ok {
			if v != i {
				t.Fatal("reordered", v, i)
			}
			i++
		} else {
			runtime.Gosched()
		}
	}
}
