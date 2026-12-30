// Package hashring holds the hand-written routing algorithms: the
// consistent-hash ring and the two schemes it is compared with.
package hashring

// A consistent-hashing ring is only as good as its hash function. We need one
// that is fast and spreads similar strings ("cache-1#1", "cache-1#2") far
// apart. It does NOT need to be cryptographically secure.

// FNV1a is the 32-bit FNV-1a hash: for every byte, XOR it in, then multiply by
// a large prime so the change ripples into the higher bits.
func FNV1a(s string) uint32 {
	h := uint32(2166136261) // FNV offset basis
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619 // FNV prime
	}
	return h
}

// fmix32 is the finalizer from MurmurHash3. FNV-1a alone is weak on the last
// few bytes of a key: keys that differ only in a trailing digit land close
// together on the ring. The shift-xor-multiply rounds make every input bit
// affect every output bit ("avalanche").
func fmix32(h uint32) uint32 {
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	h ^= h >> 16
	return h
}

// HashFunc maps a string to a position on the ring [0, 2^32).
type HashFunc func(string) uint32

// Hash is what the router uses.
func Hash(s string) uint32 { return fmix32(FNV1a(s)) }

// SumHash is a deliberately bad hash (add up the bytes). The demo uses it to
// show that consistent hashing cannot rescue a clumpy hash function.
func SumHash(s string) uint32 {
	var h uint32
	for i := 0; i < len(s); i++ {
		h += uint32(s[i])
	}
	return h
}
