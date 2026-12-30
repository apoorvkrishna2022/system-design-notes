package checksum

// CRC-32C (Castagnoli), written out by hand.
//
// A CRC treats the data as one huge binary polynomial and keeps the remainder
// after dividing it by a fixed 33-bit polynomial. Any single bit flip, and any
// burst of errors up to 32 bits long, changes the remainder. It detects
// accidents (bit rot, torn writes), NOT attackers: use a cryptographic hash
// for that. The table lets us consume one byte per step instead of one bit.

var crcTable [256]uint32

func init() {
	const poly = 0x82f63b78 // Castagnoli polynomial, bit-reversed
	for i := range crcTable {
		c := uint32(i)
		for bit := 0; bit < 8; bit++ {
			if c&1 != 0 {
				c = c>>1 ^ poly
			} else {
				c >>= 1
			}
		}
		crcTable[i] = c
	}
}

func CRC32C(data []byte) uint32 {
	c := ^uint32(0)
	for _, b := range data {
		c = crcTable[byte(c)^b] ^ c>>8
	}
	return ^c
}
