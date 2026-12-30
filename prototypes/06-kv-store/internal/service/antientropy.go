package service

import (
	"encoding/json"
	"slices"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/merkle"
)

// Anti-entropy repairs replicas that have drifted apart, for example after a
// disk was lost, by comparing Merkle trees and shipping only what differs.

// shared returns the keys on n that both a and b are responsible for, along
// with their canonical encoding for hashing.
func (c *Cluster) shared(n *node, a, b string) (map[string][]domain.Version, map[string][]byte, error) {
	all, err := n.repo.All()
	if err != nil {
		return nil, nil, err
	}
	enc := map[string][]byte{}
	for k, vs := range all {
		home, _ := c.ring.Preference(k, c.quorum.N)
		if !slices.Contains(home, a) || !slices.Contains(home, b) {
			delete(all, k)
			continue
		}
		if enc[k], err = json.Marshal(vs); err != nil {
			return nil, nil, err
		}
	}
	return all, enc, nil
}

func (c *Cluster) syncPair(a, b *node, st *domain.SyncStats) error {
	dataA, encA, err := c.shared(a, a.id, b.id)
	if err != nil {
		return err
	}
	dataB, encB, err := c.shared(b, a.id, b.id)
	if err != nil {
		return err
	}
	union := map[string]bool{}
	for k := range dataA {
		union[k] = true
	}
	for k := range dataB {
		union[k] = true
	}
	st.KeysShared += len(union)

	// In production each side builds its own tree and only hashes travel.
	differing, compared := merkle.Diff(merkle.Build(encA), merkle.Build(encB))
	st.HashesCompared += compared
	for k := range union {
		if !slices.Contains(differing, merkle.Bucket(k)) {
			continue
		}
		merged := domain.Reconcile(dataA[k], dataB[k])
		want, err := json.Marshal(merged)
		if err != nil {
			return err
		}
		for _, side := range []struct {
			n    *node
			have []byte
		}{{a, encA[k]}, {b, encB[k]}} {
			if string(side.have) != string(want) {
				if err := side.n.repo.Merge(k, merged); err != nil {
					return err
				}
				st.KeysSent++
			}
		}
	}
	return nil
}

// AntiEntropy syncs every reachable pair of nodes.
func (c *Cluster) AntiEntropy() (domain.SyncStats, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var st domain.SyncStats
	for i, a := range c.ids {
		for _, b := range c.ids[i+1:] {
			if !c.net.Reachable(a, b) {
				continue
			}
			if err := c.syncPair(c.nodes[a], c.nodes[b], &st); err != nil {
				return st, err
			}
		}
	}
	return st, nil
}
