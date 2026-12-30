package repository

import (
	"slices"
	"sort"
	"strings"
	"sync"

	"prototypes/24-object-storage/internal/domain"
)

// Metadata is kept apart from data so each scales on its own: metadata is tiny
// and queried by name; data is huge and fetched by ID.

type BucketRepository interface {
	Create(b domain.Bucket) error
	Get(name string) (domain.Bucket, error)
}

type ObjectRepository interface {
	Append(bucket, key string, v domain.Version)  // keep history
	Replace(bucket, key string, v domain.Version) // drop history
	Versions(bucket, key string) []domain.Version // oldest first
	Remove(bucket, key, versionID string)         // "" removes every version
	// List returns visible keys after `after`, plus the marker for the next
	// page ("" if none) and how many rows had to be examined.
	List(bucket, prefix, after string, limit int) (keys []string, next string, examined int)
	LiveBlobs() map[string]bool // the "mark" phase of garbage collection
}

type Buckets struct {
	mu sync.RWMutex
	m  map[string]domain.Bucket
}

func NewBuckets() *Buckets { return &Buckets{m: map[string]domain.Bucket{}} }

func (r *Buckets) Create(b domain.Bucket) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[b.Name]; ok {
		return domain.ErrExists
	}
	r.m[b.Name] = b
	return nil
}

func (r *Buckets) Get(name string) (domain.Bucket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.m[name]
	if !ok {
		return b, domain.ErrNoBucket
	}
	return b, nil
}

// ShardedObjects spreads rows over shards by a hash of "bucket/key": a point
// lookup hits exactly one shard and load spreads evenly. The price is listing,
// because the keys of one bucket are scattered over all shards. So a second,
// denormalised listing table is kept per bucket, sorted by key.
type ShardedObjects struct {
	hash func(string) uint64

	mu      sync.RWMutex
	shards  []map[string][]domain.Version // "bucket/key" -> versions
	listing map[string][]string           // bucket -> sorted visible keys
}

func NewShardedObjects(shards int, hash func(string) uint64) *ShardedObjects {
	r := &ShardedObjects{hash: hash, listing: map[string][]string{}}
	for i := 0; i < shards; i++ {
		r.shards = append(r.shards, map[string][]domain.Version{})
	}
	return r
}

func (r *ShardedObjects) shard(full string) map[string][]domain.Version {
	return r.shards[r.hash(full)%uint64(len(r.shards))]
}

func (r *ShardedObjects) Append(bucket, key string, v domain.Version) {
	r.mu.Lock()
	defer r.mu.Unlock()
	full := bucket + "/" + key
	s := r.shard(full)
	s[full] = append(s[full], v)
	r.index(bucket, key)
}

func (r *ShardedObjects) Replace(bucket, key string, v domain.Version) {
	r.mu.Lock()
	defer r.mu.Unlock()
	full := bucket + "/" + key
	r.shard(full)[full] = []domain.Version{v}
	r.index(bucket, key)
}

func (r *ShardedObjects) Versions(bucket, key string) []domain.Version {
	r.mu.RLock()
	defer r.mu.RUnlock()
	full := bucket + "/" + key
	return slices.Clone(r.shard(full)[full])
}

func (r *ShardedObjects) Remove(bucket, key, versionID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	full := bucket + "/" + key
	s := r.shard(full)
	vs := s[full]
	if versionID == "" {
		vs = nil
	} else {
		vs = slices.DeleteFunc(vs, func(v domain.Version) bool { return v.VersionID == versionID })
	}
	if len(vs) == 0 {
		delete(s, full)
	} else {
		s[full] = vs
	}
	r.index(bucket, key)
}

// index keeps the sorted listing table in step, using binary search.
func (r *ShardedObjects) index(bucket, key string) {
	full := bucket + "/" + key
	vs := r.shard(full)[full]
	visible := len(vs) > 0 && !vs[len(vs)-1].DeleteMarker
	keys := r.listing[bucket]
	i, found := slices.BinarySearch(keys, key)
	switch {
	case visible && !found:
		r.listing[bucket] = slices.Insert(keys, i, key)
	case !visible && found:
		r.listing[bucket] = slices.Delete(keys, i, i+1)
	}
}

// List does one binary search in the listing table, then reads sequentially.
func (r *ShardedObjects) List(bucket, prefix, after string, limit int) ([]string, string, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.listing[bucket]
	return page(all[sort.SearchStrings(all, max(prefix, after)):], prefix, after, limit)
}

// page reads from a sorted slice that starts at or before the first match.
func page(sorted []string, prefix, after string, limit int) (keys []string, next string, examined int) {
	for _, k := range sorted {
		examined++
		if !strings.HasPrefix(k, prefix) {
			break
		}
		if k <= after {
			continue
		}
		if len(keys) == limit {
			return keys, keys[len(keys)-1], examined
		}
		keys = append(keys, k)
	}
	return keys, "", examined
}

func (r *ShardedObjects) LiveBlobs() map[string]bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	live := map[string]bool{}
	for _, s := range r.shards {
		for _, vs := range s {
			for _, v := range vs {
				for _, id := range v.BlobIDs {
					live[id] = true
				}
			}
		}
	}
	return live
}

// ScatterGather is the same repository WITHOUT the listing table: every page of
// every listing asks all shards, merges and sorts. Only List differs.
type ScatterGather struct{ *ShardedObjects }

func (r ScatterGather) List(bucket, prefix, after string, limit int) ([]string, string, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var matched []string
	rows := 0
	for _, s := range r.shards {
		for full, vs := range s {
			rows++
			if key, ok := strings.CutPrefix(full, bucket+"/"); ok && strings.HasPrefix(key, prefix) && !vs[len(vs)-1].DeleteMarker {
				matched = append(matched, key)
			}
		}
	}
	sort.Strings(matched)
	keys, next, _ := page(matched, prefix, after, limit)
	return keys, next, rows
}
