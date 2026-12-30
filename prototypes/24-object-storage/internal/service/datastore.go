// Package service is the business logic. It depends on repository interfaces
// only, injected through constructors.
package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

	"prototypes/24-object-storage/internal/cluster"
	"prototypes/24-object-storage/internal/domain"
	"prototypes/24-object-storage/internal/erasure"
	"prototypes/24-object-storage/internal/hashring"
	"prototypes/24-object-storage/internal/repository"
)

// DataStore is the routing + placement service. It knows nothing about bucket
// or object names: it stores a byte slice and returns an opaque ID.
type DataStore struct {
	Nodes      []*cluster.Node
	ring       *hashring.Ring[*cluster.Node]
	byName     map[string]*cluster.Node
	placements repository.PlacementRepository
}

func NewDataStore(nodes []*cluster.Node, placements repository.PlacementRepository) *DataStore {
	ds := &DataStore{Nodes: nodes, ring: hashring.New(nodes, 64), byName: map[string]*cluster.Node{}, placements: placements}
	for _, n := range nodes {
		ds.byName[n.ID] = n
	}
	return ds
}

// Node returns the machine called name, or nil.
func (ds *DataStore) Node(name string) *cluster.Node { return ds.byName[name] }

// Locate tells where a blob's chunks are, ordered by shard index.
func (ds *DataStore) Locate(id string) (repository.BlobInfo, bool) {
	info, ok := ds.placements.Get(id)
	slices.SortFunc(info.Chunks, func(a, b repository.Chunk) int { return a.Index - b.Index })
	return info, ok
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Put returns only after every copy or shard is on disk (strong consistency:
// a later read on any node sees it). The price is waiting for the slowest one.
func (ds *DataStore) Put(data []byte, p domain.Policy) (string, error) {
	id := newID()
	var pieces [][]byte
	if p.K > 0 {
		rs, err := erasure.NewReedSolomon(p.K, p.M)
		if err != nil {
			return "", err
		}
		pieces = rs.Split(data)
	} else {
		for i := 0; i < p.Replicas; i++ {
			pieces = append(pieces, data)
		}
	}
	nodes := ds.ring.Place(id, len(pieces), nil)
	if len(nodes) < len(pieces) {
		return "", errors.New("not enough healthy data nodes")
	}
	info := repository.BlobInfo{Policy: p, Size: len(data)}
	for i, piece := range pieces { // nodes[0] is the "primary"
		c := repository.Chunk{ID: fmt.Sprintf("%s.%d", id, i), Index: i, Node: nodes[i].ID}
		if err := nodes[i].Put(c.ID, piece); err != nil {
			return "", fmt.Errorf("write %s: %w", c.Node, err) // GC removes partial writes
		}
		info.Chunks = append(info.Chunks, c)
	}
	ds.placements.Save(id, info)
	return id, nil
}

func (ds *DataStore) Get(id string) ([]byte, domain.ReadStats, error) {
	var st domain.ReadStats
	b, ok := ds.Locate(id)
	if !ok {
		return nil, st, errors.New("unknown blob")
	}
	if b.Policy.K == 0 { // replication: one healthy copy is enough
		for _, c := range b.Chunks {
			if data, err := ds.byName[c.Node].Get(c.ID); err == nil {
				st.NodesRead = 1
				return data, st, nil
			}
		}
		return nil, st, errors.New("all replicas unavailable")
	}
	// Erasure coding: collect any k shards, preferring data shards (indexes
	// 0..k-1) because they need no maths.
	shards := make([][]byte, b.Policy.K+b.Policy.M)
	for _, c := range b.Chunks {
		if st.NodesRead == b.Policy.K {
			break
		}
		data, err := ds.byName[c.Node].Get(c.ID)
		if err != nil {
			continue // a dead node or corrupt shard is just an "erasure"
		}
		shards[c.Index] = data
		st.NodesRead++
		st.Reconstructed = st.Reconstructed || c.Index >= b.Policy.K
	}
	rs, err := erasure.NewReedSolomon(b.Policy.K, b.Policy.M)
	if err != nil {
		return nil, st, err
	}
	if err := rs.Reconstruct(shards); err != nil {
		return nil, st, err
	}
	out := make([]byte, 0, b.Size)
	for _, s := range shards[:b.Policy.K] {
		out = append(out, s...)
	}
	return out[:b.Size], st, nil
}

// repair finds chunks that are gone or corrupt and rebuilds them on healthy
// nodes. Doing this quickly is what gives high durability: data is lost only if
// more failures happen BEFORE repair finishes. It doubles as the background
// "scrubber" that checks checksums.
func (ds *DataStore) repair() (rep domain.RepairReport) {
	for _, id := range ds.placements.IDs() {
		b, ok := ds.Locate(id)
		if !ok {
			continue
		}
		var good, bad []repository.Chunk
		data := map[int][]byte{}
		for _, c := range b.Chunks {
			d, err := ds.byName[c.Node].Get(c.ID)
			if err != nil {
				bad = append(bad, c)
				continue
			}
			good = append(good, c)
			data[c.Index] = d
		}
		if len(bad) == 0 {
			continue
		}
		rep.Missing += len(bad)
		var rebuilt func(int) []byte
		if b.Policy.K == 0 {
			if len(good) == 0 {
				rep.Unavailable++
				continue
			}
			src := data[good[0].Index]
			rep.BytesRead += int64(len(src) * len(bad))
			rebuilt = func(int) []byte { return src }
		} else {
			shards := make([][]byte, b.Policy.K+b.Policy.M)
			for i, d := range data {
				shards[i] = d
			}
			rs, err := erasure.NewReedSolomon(b.Policy.K, b.Policy.M)
			if err != nil || rs.Reconstruct(shards) != nil {
				rep.Unavailable++
				continue
			}
			// EC repair must pull k shards to rebuild even a single one.
			rep.BytesRead += int64(len(shards[0]) * b.Policy.K)
			rebuilt = func(i int) []byte { return shards[i] }
		}
		var used []*cluster.Node
		for _, c := range good {
			used = append(used, ds.byName[c.Node])
		}
		var lost []repository.Chunk // not rebuilt this time: keep their old entry
		for _, c := range bad {
			target := ds.ring.Place(id, 1, used)
			if len(target) == 0 || target[0].Put(c.ID, rebuilt(c.Index)) != nil {
				lost = append(lost, c)
				continue
			}
			if target[0].ID != c.Node {
				ds.byName[c.Node].Delete(c.ID)
			}
			used = append(used, target[0])
			good = append(good, repository.Chunk{ID: c.ID, Index: c.Index, Node: target[0].ID})
			rep.Rebuilt++
		}
		b.Chunks = append(good, lost...)
		ds.placements.Save(id, b)
	}
	return rep
}

// sweep deletes every blob that no metadata record references.
func (ds *DataStore) sweep(live map[string]bool) (deleted int) {
	want := map[string]map[string]bool{} // node -> chunk IDs it should hold
	for _, id := range ds.placements.IDs() {
		b, _ := ds.placements.Get(id)
		if !live[id] {
			for _, c := range b.Chunks {
				ds.byName[c.Node].Delete(c.ID)
			}
			ds.placements.Delete(id)
			deleted++
			continue
		}
		for _, c := range b.Chunks {
			if want[c.Node] == nil {
				want[c.Node] = map[string]bool{}
			}
			want[c.Node][c.ID] = true
		}
	}
	// Reconcile each node with the cluster map. A node that was down while its
	// chunks were rebuilt elsewhere (or missed a delete) still holds stale
	// copies; drop everything the map does not place on it.
	for _, n := range ds.Nodes {
		n.Retain(want[n.ID])
	}
	return deleted
}

// Usage is the total bytes and files on all disks.
func (ds *DataStore) Usage() (bytes int64, files int) {
	for _, n := range ds.Nodes {
		b, f := n.Usage()
		bytes += b
		files += f
	}
	return bytes, files
}
