package erasure

import (
	"bytes"
	"testing"
)

func TestGF256EveryNonZeroHasInverse(t *testing.T) {
	for a := 1; a < 256; a++ {
		if gfMul(byte(a), gfInv(byte(a))) != 1 {
			t.Fatalf("inverse of %d is wrong", a)
		}
	}
}

// Every way of losing up to m shards must be recoverable.
func TestAllErasurePatterns(t *testing.T) {
	rs, err := NewReedSolomon(8, 4)
	if err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 1001)
	for i := range data {
		data[i] = byte(i*31 + i/7)
	}
	orig := rs.Split(data)
	for mask := 0; mask < 1<<12; mask++ {
		shards := make([][]byte, 12)
		lost := 0
		for i := range shards {
			if mask&(1<<i) != 0 {
				lost++
			} else {
				shards[i] = orig[i]
			}
		}
		err := rs.Reconstruct(shards)
		if lost > 4 {
			if err == nil {
				t.Fatalf("mask %012b: recovered with only %d shards", mask, 12-lost)
			}
			continue
		}
		if err != nil {
			t.Fatalf("mask %012b: %v", mask, err)
		}
		for i := range shards {
			if !bytes.Equal(shards[i], orig[i]) {
				t.Fatalf("mask %012b: shard %d differs", mask, i)
			}
		}
	}
}
