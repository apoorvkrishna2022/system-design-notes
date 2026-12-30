package sim

import (
	"slices"
	"testing"
	"time"
)

func TestSchedulerOrder(t *testing.T) {
	var s Sim
	var got []int
	for _, d := range []int{5, 1, 4, 1, 3} {
		s.After(time.Duration(d), func() { got = append(got, d) })
	}
	s.Drain()
	if !slices.Equal(got, []int{1, 1, 3, 4, 5}) {
		t.Fatal(got)
	}
}
