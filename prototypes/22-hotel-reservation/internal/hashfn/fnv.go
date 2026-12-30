// Package hashfn holds the hand-written hash used for sharding and checksums.
package hashfn

// FNV1a is the 64-bit FNV-1a hash, written out by hand.
//
// Start from a fixed "offset basis"; for every byte XOR it in and multiply by a
// large prime. The XOR injects the byte into the low bits and the multiply
// smears it upwards, so similar inputs ("hotel-1", "hotel-2") end up far apart.
// It is fast and well spread but NOT cryptographic: anyone can forge collisions.
// Here it picks shards and detects torn log records.
func FNV1a(s []byte) uint64 {
	h := uint64(14695981039346656037)
	for _, b := range s {
		h ^= uint64(b)
		h *= 1099511628211
	}
	return h
}
