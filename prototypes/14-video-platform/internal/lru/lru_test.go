package lru

import "testing"

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c := New(2)
	c.Touch(1)
	c.Touch(2)
	c.Touch(1)
	c.Touch(3) // evicts 2
	if !c.Touch(1) || c.Touch(2) {
		t.Fatal("wrong entry evicted")
	}
}
