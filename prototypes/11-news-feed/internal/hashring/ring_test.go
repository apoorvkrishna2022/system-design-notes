package hashring

import (
	"strconv"
	"testing"
)

func TestAddingAShardMovesOnlyAFraction(t *testing.T) {
	a, b := New(4, 200), New(5, 200)
	moved := 0
	for i := range 10000 {
		k := "user" + strconv.Itoa(i)
		if a.Shard(k) != b.Shard(k) {
			moved++
			if b.Shard(k) != 4 {
				t.Fatal("a key moved between old shards")
			}
		}
	}
	if moved < 1000 || moved > 3000 {
		t.Fatal("expected about a fifth to move, got", moved)
	}
}
