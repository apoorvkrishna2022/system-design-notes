// Package checksum is a hand-written CRC32.
package checksum

// CRC32 (IEEE polynomial), written out by hand.
//
// A CRC treats the message as one huge binary polynomial and keeps the
// remainder of dividing it by a fixed polynomial (mod 2, so subtraction is
// XOR). Any single burst of damage up to 32 bits changes the remainder, which
// is why logs use it to detect torn writes and bit rot. It is NOT a secure
// hash: it detects accidents, not attackers.
//
// Doing the division bit by bit costs 8 steps per byte, so we precompute the
// effect of every possible byte once and then do one table lookup per byte.

var crcTable = func() (t [256]uint32) {
	const poly = 0xEDB88320 // bit-reversed form of 0x04C11DB7
	for i := range t {
		c := uint32(i)
		for bit := 0; bit < 8; bit++ {
			if c&1 == 1 {
				c = c>>1 ^ poly
			} else {
				c >>= 1
			}
		}
		t[i] = c
	}
	return t
}()

// CRC32 returns the IEEE CRC-32 of b.
func CRC32(b []byte) uint32 {
	c := ^uint32(0)
	for _, x := range b {
		c = crcTable[byte(c)^x] ^ c>>8
	}
	return ^c
}
