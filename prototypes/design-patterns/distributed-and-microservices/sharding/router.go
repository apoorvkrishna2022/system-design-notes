package main

import "slices"

// Router decides which shard owns a user. The strategies are interchangeable.
type Router interface {
	Shard(userID string) int
}

// fnv1a is a small non-cryptographic hash: XOR each byte, multiply by a prime.
func fnv1a(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// Modulo spreads evenly but remaps most keys when N changes.
type Modulo struct{ N int }

func (m Modulo) Shard(k string) int { return int(fnv1a(k) % uint64(m.N)) }

// Range keeps neighbours together (good for scans, bad for monotonic keys).
// Bounds are the sorted exclusive upper bounds of all shards but the last.
type Range struct{ Bounds []string }

func (r Range) Shard(k string) int {
	i, found := slices.BinarySearch(r.Bounds, k)
	if found {
		i++
	}
	return i
}

// Directory maps a fixed number of virtual buckets to shards. Resharding moves
// whole buckets, only as many as the new shard needs.
type Directory struct{ Buckets []int }

func NewDirectory(buckets, shards int) Directory {
	d := Directory{make([]int, buckets)}
	for i := range d.Buckets {
		d.Buckets[i] = i % shards
	}
	return d
}

// AddShard returns a new directory in which shard n (the next one) has taken its
// fair share of buckets, always from the currently fullest shard.
func (d Directory) AddShard() Directory {
	out := Directory{slices.Clone(d.Buckets)}
	n := slices.Max(out.Buckets) + 1
	count := make([]int, n)
	for _, s := range out.Buckets {
		count[s]++
	}
	for range len(out.Buckets) / (n + 1) {
		from := slices.Index(count, slices.Max(count))
		out.Buckets[slices.Index(out.Buckets, from)] = n
		count[from]--
	}
	return out
}

func (d Directory) Shard(k string) int { return d.Buckets[fnv1a(k)%uint64(len(d.Buckets))] }
