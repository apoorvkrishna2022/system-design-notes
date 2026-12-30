// Package gorilla compresses one series' samples the way Facebook's Gorilla
// paper describes.
//
// TIMESTAMPS: samples arrive at a steady interval, so store the change of the
// interval ("delta of delta"). On schedule that is 0, which costs ONE bit.
//
// VALUES: neighbouring floats share their sign, exponent and often more, so
// XOR with the previous value leaves mostly zeros. Store only the non-zero
// middle part. An unchanged value costs ONE bit.
package gorilla

import (
	"math"
	"math/bits"

	"prototypes/20-metrics-monitoring/internal/domain"
)

// Chunk is an append-only compressed block. The zero value is ready to use.
type Chunk struct {
	w        bitWriter
	count    int
	minT     int64
	maxT     int64
	delta    int64  // previous timestamp delta
	value    uint64 // previous value bits
	leading  int    // zero window of the previous XOR
	trailing int
}

func (c *Chunk) Count() int  { return c.count }
func (c *Chunk) Bytes() int  { return len(c.w.b) }
func (c *Chunk) MinT() int64 { return c.minT }
func (c *Chunk) MaxT() int64 { return c.maxT }

// Buckets for delta-of-delta: a prefix says how many bits follow.
var buckets = []struct {
	prefix     uint64
	prefixBits int
	bits       int
}{{0b10, 2, 7}, {0b110, 3, 12}, {0b1110, 4, 20}, {0b1111, 4, 64}}

// Append adds a sample newer than all previous ones.
func (c *Chunk) Append(t int64, v float64) {
	vb := math.Float64bits(v)
	if c.count == 0 {
		c.w.write(uint64(t), 64)
		c.w.write(vb, 64)
		c.minT, c.leading = t, -1
	} else {
		delta := t - c.maxT
		c.writeDoD(delta - c.delta)
		c.delta = delta
		c.writeXOR(vb ^ c.value)
	}
	c.maxT, c.value = t, vb
	c.count++
}

func (c *Chunk) writeDoD(dod int64) {
	if dod == 0 {
		c.w.write(0, 1)
		return
	}
	for _, b := range buckets {
		if b.bits == 64 || (dod >= -(1<<(b.bits-1)) && dod < 1<<(b.bits-1)) {
			c.w.write(b.prefix, b.prefixBits)
			c.w.write(uint64(dod), b.bits)
			return
		}
	}
}

func (c *Chunk) writeXOR(x uint64) {
	if x == 0 {
		c.w.write(0, 1)
		return
	}
	c.w.write(1, 1)
	lead, trail := min(bits.LeadingZeros64(x), 31), bits.TrailingZeros64(x)
	if c.leading >= 0 && lead >= c.leading && trail >= c.trailing {
		// The meaningful bits fit the previous window: no need to describe it.
		c.w.write(0, 1)
		c.w.write(x>>c.trailing, 64-c.leading-c.trailing)
		return
	}
	c.leading, c.trailing = lead, trail
	n := 64 - lead - trail
	c.w.write(1, 1)
	c.w.write(uint64(lead), 5)
	c.w.write(uint64(n-1), 6)
	c.w.write(x>>trail, n)
}

// Samples decompresses the chunk by replaying the encoder's state.
func (c *Chunk) Samples() ([]domain.Sample, error) {
	if c.count == 0 {
		return nil, nil
	}
	r := &bitReader{b: c.w.b}
	t := int64(r.read(64))
	v := r.read(64)
	out := make([]domain.Sample, 1, c.count)
	out[0] = domain.Sample{T: t, V: math.Float64frombits(v)}
	var delta int64
	var leading, trailing int
	for len(out) < c.count && r.err == nil {
		// Count leading 1s of the prefix (at most 4) to find the bucket.
		ones := 0
		for ones < 4 && r.read(1) == 1 {
			ones++
		}
		if ones > 0 {
			n := buckets[ones-1].bits
			u := r.read(n)
			if n < 64 && u >= 1<<(n-1) { // sign extend
				u |= ^uint64(0) << n
			}
			delta += int64(u)
		}
		t += delta
		if r.read(1) == 1 {
			if r.read(1) == 1 {
				leading = int(r.read(5))
				trailing = 64 - leading - int(r.read(6)) - 1
			}
			v ^= r.read(64-leading-trailing) << trailing
		}
		out = append(out, domain.Sample{T: t, V: math.Float64frombits(v)})
	}
	return out, r.err
}
