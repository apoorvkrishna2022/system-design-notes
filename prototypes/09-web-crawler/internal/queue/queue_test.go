package queue

import "testing"

func TestFIFOAcrossGrowthAndWrap(t *testing.T) {
	var q Queue[int]
	next := 0
	for i := 0; i < 1000; i++ {
		q.Push(i)
		if i%3 == 0 {
			if got := q.Pop(); got != next {
				t.Fatal(got, next)
			}
			next++
		}
	}
	for q.Len() > 0 {
		if got := q.Pop(); got != next {
			t.Fatal(got, next)
		}
		next++
	}
}
