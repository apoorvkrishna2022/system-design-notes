// Package hashing is FNV-1a: XOR each byte in, multiply by a large prime.
// It decides which partition (and so which aggregation node) owns a key.
package hashing

func FNV1a(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	return h
}

// Partition maps a key to one of n partitions.
func Partition(key string, n int) int { return int(FNV1a(key) % uint32(n)) }
