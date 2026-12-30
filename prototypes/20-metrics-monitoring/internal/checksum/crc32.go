// Package checksum is a hand-written table-driven CRC32 (IEEE): the remainder
// of polynomial division, used to detect a half-written or damaged record.
package checksum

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

// CRC32 processes one byte per table lookup instead of 8 shift steps.
func CRC32(b []byte) uint32 {
	c := ^uint32(0)
	for _, x := range b {
		c = table[byte(c)^x] ^ c>>8
	}
	return ^c
}
