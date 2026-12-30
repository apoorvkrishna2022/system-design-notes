package hashring

import (
	"strconv"
	"testing"
)

func TestOnlyDeadOwnersKeysMove(t *testing.T) {
	a, b := New([]string{"x", "y", "z"}, 100), New([]string{"x", "y"}, 100)
	count := map[string]int{}
	for i := range 3000 {
		k := "h" + strconv.Itoa(i)
		count[a.Owner(k)]++
		if a.Owner(k) != "z" && a.Owner(k) != b.Owner(k) {
			t.Fatal("a surviving collector's target moved")
		}
	}
	for o, n := range count {
		if n < 600 || n > 1400 {
			t.Errorf("unbalanced: %s=%d", o, n)
		}
	}
}
