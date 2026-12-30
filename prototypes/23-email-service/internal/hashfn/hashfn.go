// Package hashfn holds the hand-written non-cryptographic hash used by the hash
// ring, the bloom filter and the torn-write checksums.
package hashfn

// FNV1a: XOR in a byte, multiply by a prime, repeat. Fast and well spread, but
// anyone can forge collisions.
func FNV1a(s []byte) uint64 {
	h := uint64(14695981039346656037)
	for _, b := range s {
		h ^= uint64(b)
		h *= 1099511628211
	}
	return h
}

// Mix (the finaliser of splitmix64) scrambles further: FNV leaves similar short
// strings ("p0#1", "p0#2") too close together for ring points.
func Mix(x uint64) uint64 {
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}
