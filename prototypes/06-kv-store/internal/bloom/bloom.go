// Package bloom answers "is this key in the set?" with "definitely not" or
// "probably", using a few bits per key. Storage engines use it to skip files
// without touching the disk. Adding a key sets k bits; a lookup that finds any
// of them clear proves the key was never added.
package bloom

// hashes is k, the number of bits set per key.
const hashes = 7

// Filter is the bit array. Bits is exported so it can be written to disk.
type Filter struct{ Bits []byte }

// New sizes the filter at about 10 bits per key, which with 7 hash functions
// gives roughly a 1% false-positive rate.
func New(keys int) *Filter { return &Filter{Bits: make([]byte, max(keys*10/8, 8))} }

// hash64 is 64-bit FNV-1a followed by a bit mixer.
func hash64(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	return h
}

// positions derives k hash functions from one 64-bit hash ("double hashing":
// h1 + i*h2), which behaves as well as k independent hashes.
func (f *Filter) positions(key string, fn func(bit uint64) bool) bool {
	h := hash64(key)
	h1, h2 := h&0xffffffff, h>>32|1
	for i := range hashes {
		if !fn((h1 + uint64(i)*h2) % uint64(len(f.Bits)*8)) {
			return false
		}
	}
	return true
}

// Add records a key.
func (f *Filter) Add(key string) {
	f.positions(key, func(i uint64) bool { f.Bits[i/8] |= 1 << (i % 8); return true })
}

// MayContain is false only if the key was definitely never added.
func (f *Filter) MayContain(key string) bool {
	return f.positions(key, func(i uint64) bool { return f.Bits[i/8]&(1<<(i%8)) != 0 })
}
