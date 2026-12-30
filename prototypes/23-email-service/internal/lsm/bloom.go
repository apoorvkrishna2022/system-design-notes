package lsm

import "prototypes/23-email-service/internal/hashfn"

// Bloom filter: a bit array answering "is this key possibly in the file?".
// Adding a key sets k bits; if any of a key's k bits is 0 the key is definitely
// absent. False positives happen, false negatives never, so a "no" safely skips
// a disk read. About 10 bits and 7 hashes per key give ~1% false positives.

const (
	bloomBitsPerKey = 10
	bloomHashes     = 7
)

type bloom struct{ bits []uint64 }

func newBloom(keys int) *bloom {
	return &bloom{bits: make([]uint64, keys*bloomBitsPerKey/64+1)}
}

// positions derives k hashes from two ("double hashing"): h1 + i*h2.
func (b *bloom) positions(key string, visit func(word int, mask uint64) bool) bool {
	h1 := hashfn.Mix(hashfn.FNV1a([]byte(key)))
	h2 := hashfn.Mix(h1) | 1
	n := uint64(len(b.bits) * 64)
	for i := range uint64(bloomHashes) {
		p := (h1 + i*h2) % n
		if !visit(int(p/64), 1<<(p%64)) {
			return false
		}
	}
	return true
}

func (b *bloom) add(key string) {
	b.positions(key, func(w int, m uint64) bool { b.bits[w] |= m; return true })
}

func (b *bloom) mayContain(key string) bool {
	return b.positions(key, func(w int, m uint64) bool { return b.bits[w]&m != 0 })
}
