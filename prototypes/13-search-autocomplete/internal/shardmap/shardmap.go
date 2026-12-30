// Package shardmap decides which server holds which prefixes.
//
// Splitting the alphabet evenly (a-m, n-z) assumes letters are equally popular.
// They are not. So we count the real load per two-letter prefix and cut the
// sorted prefixes into contiguous ranges of roughly equal load. Ranges (not
// hashes) keep all queries sharing a prefix on one shard, so a keystroke asks
// one server only.
package shardmap

import "slices"

// Map lists the first key of every shard after shard 0, in order.
type Map struct{ Starts []string }

// Key is the part of a query the map routes on.
func Key(q string) string { return q[:min(2, len(q))] }

// Alphabetical splits a-z into n equal letter ranges (the naive way).
func Alphabetical(n int) Map {
	var m Map
	for i := 1; i < n; i++ {
		m.Starts = append(m.Starts, string(rune('a'+i*26/n)))
	}
	return m
}

// Balanced cuts the key space so that each shard gets about total/n load.
func Balanced(load map[string]float64, n int) Map {
	keys := make([]string, 0, len(load))
	total := 0.0
	for k, v := range load {
		keys = append(keys, k)
		total += v
	}
	slices.Sort(keys)
	var m Map
	sum := 0.0
	for _, k := range keys {
		// Start the next shard when the middle of this key lies past the
		// next ideal boundary.
		if len(m.Starts) < n-1 && sum+load[k]/2 > total*float64(len(m.Starts)+1)/float64(n) {
			m.Starts = append(m.Starts, k)
		}
		sum += load[k]
	}
	return m
}

// Shard returns the shard for a key by binary search. A one-letter prefix may
// span two shards; it is sent to the one holding the start of the range.
func (m Map) Shard(key string) int {
	i, found := slices.BinarySearch(m.Starts, key)
	if found {
		return i + 1
	}
	return i
}

// Shards is the number of ranges.
func (m Map) Shards() int { return len(m.Starts) + 1 }
