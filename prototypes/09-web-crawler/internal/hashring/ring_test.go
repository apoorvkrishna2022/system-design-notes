package hashring

import (
	"fmt"
	"testing"
)

func TestRemovingANodeMovesOnlyItsKeys(t *testing.T) {
	all, fewer := New([]string{"a", "b", "c"}, 100), New([]string{"a", "b"}, 100)
	for i := 0; i < 1000; i++ {
		k := fmt.Sprint("host", i)
		if all.Node(k) != "c" && all.Node(k) != fewer.Node(k) {
			t.Fatal("key moved although its node survived")
		}
	}
}
