// Package crc implements CRC-32 (IEEE). A checksum is the remainder of the data,
// read as a long binary number, divided by a fixed polynomial; a torn or
// flipped record almost certainly leaves a different remainder.
package crc

// table holds the remainder of every byte value, so the checksum advances a
// whole byte per lookup instead of a bit at a time.
var table = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			c = c>>1 ^ 0xEDB88320*(c&1) // reflected polynomial
		}
		t[i] = c
	}
	return
}()

// Sum returns the checksum of b.
func Sum(b []byte) uint32 {
	c := ^uint32(0)
	for _, x := range b {
		c = table[byte(c)^x] ^ c>>8
	}
	return ^c
}
