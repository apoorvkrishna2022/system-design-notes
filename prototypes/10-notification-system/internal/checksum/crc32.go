// Package checksum: CRC-32 (the IEEE polynomial), written out to show what a log checksum is.
//
// It treats the data as one huge binary number and keeps the remainder of
// dividing it by a fixed polynomial. Any short run of damaged bits changes the
// remainder. It detects accidents (a half-written record after a power cut); it
// is NOT a secure hash and does not stop a deliberate attacker.
package checksum

var crcTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for range 8 {
			if c&1 == 1 {
				c = 0xEDB88320 ^ (c >> 1)
			} else {
				c >>= 1
			}
		}
		t[i] = c
	}
	return t
}()

// CRC32 returns the checksum of data.
func CRC32(data []byte) uint32 {
	c := ^uint32(0)
	for _, b := range data {
		c = crcTable[byte(c)^b] ^ (c >> 8)
	}
	return ^c
}
