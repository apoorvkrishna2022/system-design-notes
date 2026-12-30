package hashring

import (
	"testing"
)

func TestConsistentHashingMovesFewKeys(t *testing.T) {
	ring := MovedFraction(New(4, 100), New(5, 100), 10000)
	mod := MovedFraction(Mod{4}, Mod{5}, 10000)
	if ring > 0.3 || mod < 0.7 {
		t.Fatalf("ring moved %.2f, mod moved %.2f", ring, mod)
	}
}
