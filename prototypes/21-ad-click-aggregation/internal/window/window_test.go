package window

import (
	"slices"
	"testing"
)

func TestWindows(t *testing.T) {
	if Tumbling(125, 60) != 120 || Tumbling(120, 60) != 120 {
		t.Error("tumbling")
	}
	if got := Hopping(125, 60, 20); !slices.Equal(got, []int64{80, 100, 120}) {
		t.Error("hopping", got)
	}
	if got := Sliding(300, 180, 60); !slices.Equal(got, []int64{120, 180, 240}) {
		t.Error("sliding", got)
	}
	if got := Session([]int64{1, 3, 4, 20, 21, 50}, 5); len(got) != 3 || len(got[0]) != 3 {
		t.Error("session", got)
	}
}
