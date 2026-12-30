package binenc

import (
	"math"
	"testing"
)

func TestRoundTripAndTruncation(t *testing.T) {
	values := []int64{0, 1, -1, 63, -64, 64, 1 << 40, math.MaxInt64, math.MinInt64}
	var b []byte
	for _, v := range values {
		b = AppendVarint(b, v)
	}
	r := &Reader{B: b}
	for _, v := range values {
		if got := r.Varint(); got != v || r.Err != nil {
			t.Fatal(got, v, r.Err)
		}
	}
	r = &Reader{B: []byte{0x80}}
	if r.Uvarint(); r.Err == nil {
		t.Fatal("truncated input accepted")
	}
}
