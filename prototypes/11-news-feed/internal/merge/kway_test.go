package merge

import (
	"slices"
	"testing"
)

func TestNewestMergesAndDeduplicates(t *testing.T) {
	got := Newest([][]uint64{{9, 5, 1}, {8, 5, 2}, nil, {10}}, 5)
	if !slices.Equal(got, []uint64{10, 9, 8, 5, 2}) {
		t.Fatal(got)
	}
}
