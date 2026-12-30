// Package fnv implements the FNV-1a hash used to partition accounts: start from
// an offset basis, then for each byte XOR it in and multiply by a prime. The
// multiply spreads every input bit across the word, so similar names land on
// unrelated shards.
package fnv

// Sum64 hashes s.
func Sum64(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}
