// Package crc32 computes the CRC-32 checksum (IEEE polynomial), used to detect
// a half-written or bit-flipped record. It treats the data as one long
// polynomial and keeps the remainder of dividing by a fixed one; the table
// precomputes eight division steps per byte value.
package crc32

var table = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			if c&1 == 1 {
				c = c>>1 ^ 0xEDB88320
			} else {
				c >>= 1
			}
		}
		t[i] = c
	}
	return t
}()

// Checksum returns the CRC of data.
func Checksum(data []byte) uint32 {
	c := ^uint32(0)
	for _, b := range data {
		c = c>>8 ^ table[byte(c)^b]
	}
	return ^c
}
