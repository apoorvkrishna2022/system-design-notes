package hashring

import (
	"fmt"
	"testing"
)

func TestAddingANodeMovesFewKeys(t *testing.T) {
	before := New([]string{"a", "b", "c", "d"})
	after := New([]string{"a", "b", "c", "d", "e"})
	moved := 0
	for i := range 10000 {
		k := fmt.Sprint(i)
		if before.Owner(k) != after.Owner(k) {
			moved++
			if after.Owner(k) != "e" {
				t.Fatal("keys may only move to the new node")
			}
		}
	}
	if moved < 1400 || moved > 2600 {
		t.Fatal("moved", moved)
	}
}
