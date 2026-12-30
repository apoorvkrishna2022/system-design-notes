// Package partitioner maps message keys to partitions.
package partitioner

// The partitioner answers "which partition does this key belong to?".
// Same key -> same partition -> the key's messages keep their order.
//
// FNV-1a: start from a constant, then for every byte XOR it in and multiply by
// a large prime. The multiply spreads each byte's influence upwards, so similar
// keys ("user-1", "user-2") land far apart.
// FNV1a hashes s.
func FNV1a(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// For is hash(key) % numPartitions, as in the chapter. Note the
// consequence: changing numPartitions moves keys, so ordering per key is only
// guaranteed while the partition count stays fixed.
func For(key string, numPartitions int) int {
	return int(FNV1a(key) % uint32(numPartitions))
}
