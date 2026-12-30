// Package hashfn is a hand-written non-cryptographic 64-bit hash.
package hashfn

// Sum64 is FNV-1a (XOR a byte in, multiply by a large prime) followed by the
// splitmix64 finalizer so that every input bit affects every output bit.
// SimHash, the bloom filter and the hash ring all rely on that spread.
func Sum64(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	return h ^ h>>31
}
