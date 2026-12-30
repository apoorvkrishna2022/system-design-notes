// Package merkle is a hash tree used to find which parts of two data sets
// differ without comparing every item. The key space is cut into buckets; each
// leaf hashes one bucket and each parent hashes its two children. Equal roots
// mean equal data; otherwise only the differing branches are explored.
package merkle

import (
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"slices"

	"prototypes/06-kv-store/internal/hashring"
)

// Buckets is the number of leaves. It must be a power of two.
const Buckets = 64

// Tree is stored as an array: node i has children 2i and 2i+1, the root is
// node 1 and the leaves are nodes Buckets..2*Buckets-1.
type Tree [2 * Buckets][sha256.Size]byte

// Bucket says which leaf a key belongs to.
func Bucket(key string) int { return int(hashring.Hash(key) % Buckets) }

// Build hashes the items. Both sides must feed keys in the same order, so they
// are sorted here.
func Build(items map[string][]byte) *Tree {
	var buckets [Buckets][]byte
	for _, k := range slices.Sorted(maps.Keys(items)) {
		// Length-prefix each field so ("ab","c") and ("a","bc") differ.
		b := Bucket(k)
		for _, field := range [][]byte{[]byte(k), items[k]} {
			buckets[b] = binary.LittleEndian.AppendUint32(buckets[b], uint32(len(field)))
			buckets[b] = append(buckets[b], field...)
		}
	}
	t := &Tree{}
	for i, b := range buckets {
		t[Buckets+i] = sha256.Sum256(b)
	}
	for i := Buckets - 1; i > 0; i-- {
		t[i] = sha256.Sum256(append(t[2*i][:], t[2*i+1][:]...))
	}
	return t
}

// Diff walks both trees from the root and returns the buckets that differ and
// how many hashes had to be compared.
func Diff(a, b *Tree) (differing []int, compared int) {
	var walk func(i int)
	walk = func(i int) {
		compared++
		if a[i] == b[i] {
			return // the whole subtree is identical
		}
		if i >= Buckets {
			differing = append(differing, i-Buckets)
			return
		}
		walk(2 * i)
		walk(2*i + 1)
	}
	walk(1)
	return differing, compared
}
