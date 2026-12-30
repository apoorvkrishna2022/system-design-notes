// Package hashslot maps keys to shards the way Redis Cluster does: CRC16 of
// the key modulo 16384 slots, with slots assigned to nodes in ranges.
package hashslot

const Slots = 16384

// CRC16 is the XMODEM variant (polynomial 0x1021): treat the input as a long
// binary number and keep the remainder of dividing it by the polynomial,
// one bit at a time.
func CRC16(s string) (crc uint16) {
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// Node returns which of n nodes owns the key.
func Node(key string, n int) int { return int(CRC16(key)%Slots) * n / Slots }
