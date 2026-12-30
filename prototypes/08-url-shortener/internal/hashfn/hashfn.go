package hashfn

// Package hashfn holds hand-written non-cryptographic hashes.
//
// Non-cryptographic hashes, written out so you can see there is no magic.
// They are fast and spread bits well, but anyone can construct collisions, so
// never use them to protect anything.

// crcTable[b] is the CRC-32 remainder of the single byte b. Precomputing it
// lets CRC32 consume 8 bits per step instead of 1.
var crcTable = func() (t [256]uint32) {
	for i := range t {
		c := uint32(i)
		for k := 0; k < 8; k++ {
			// Polynomial long division over GF(2): subtraction is XOR.
			if c&1 == 1 {
				c = 0xEDB88320 ^ (c >> 1) // IEEE polynomial, bit-reversed
			} else {
				c >>= 1
			}
		}
		t[i] = c
	}
	return
}()

// CRC32 is the IEEE CRC used by zip and Ethernet. The chapter lists it as a
// candidate URL hash; the WAL also uses it to detect torn writes.
func CRC32(data []byte) uint32 {
	c := ^uint32(0)
	for _, b := range data {
		c = crcTable[byte(c)^b] ^ (c >> 8)
	}
	return ^c
}

// FNV64 is FNV-1a: XOR a byte in, multiply by a large prime, repeat.
func FNV64(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// Mix64 is the splitMix64 finalizer. FNV's high bits are weak for short,
// similar strings; this makes every input bit affect every output bit, which
// the hash ring and bloom filter depend on.
func Mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}
