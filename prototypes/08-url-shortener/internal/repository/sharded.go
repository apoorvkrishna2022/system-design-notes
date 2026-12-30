package repository

// Sharded, replicated key-value store (stands for the relational database with
// sharding and replication from chapter 8's "Database Tier").
//
// Two keyspaces share it:
//
//	c:<code> -> link record   (redirects look up by code)
//	u:<url>  -> code          ("have we shortened this URL already?")
//
// Each is placed by hashing its own key, so both lookups go to exactly one
// shard instead of asking all of them.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"prototypes/08-url-shortener/internal/domain"
	"prototypes/08-url-shortener/internal/hashring"
	"prototypes/08-url-shortener/internal/wal"
)

type record struct{ K, V string }

type shard struct {
	mu          sync.RWMutex
	primary     map[string]string
	replica     map[string]string
	wal         *wal.WAL
	primaryDown bool
}

type ShardedStore struct {
	ring    *hashring.Ring
	shards  []*shard
	latency time.Duration // simulated network + disk time per call
	Reads   atomic.Int64
}

func OpenShardedStore(dir string, n int, latency time.Duration) (*ShardedStore, error) {
	s := &ShardedStore{ring: hashring.New(n, 100), latency: latency}
	for i := 0; i < n; i++ {
		sh := &shard{primary: map[string]string{}, replica: map[string]string{}}
		log, err := wal.Open(filepath.Join(dir, fmt.Sprintf("shard-%d.wal", i)), func(b []byte) {
			var r record
			if json.Unmarshal(b, &r) == nil {
				sh.primary[r.K], sh.replica[r.K] = r.V, r.V
			}
		})
		if err != nil {
			return nil, err
		}
		sh.wal = log
		s.shards = append(s.shards, sh)
	}
	return s, nil
}

func (s *ShardedStore) shardFor(key string) *shard { return s.shards[s.ring.Shard(key)] }

// Get reads from the primary, or from the replica when the primary is down.
func (s *ShardedStore) get(key string) (string, error) {
	s.Reads.Add(1)
	time.Sleep(s.latency)
	sh := s.shardFor(key)
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	data := sh.primary
	if sh.primaryDown {
		data = sh.replica
	}
	v, ok := data[key]
	if !ok {
		return "", domain.ErrNotFound
	}
	return v, nil
}

// PutIfAbsent is the database's unique constraint. Check and write happen under
// one lock, so exactly one of any number of racing writers wins. It returns the
// value that ended up stored and whether this call stored it.
func (s *ShardedStore) putIfAbsent(key, val string) (string, bool, error) {
	time.Sleep(s.latency)
	sh := s.shardFor(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if sh.primaryDown {
		return "", false, domain.ErrUnavailable
	}
	if old, ok := sh.primary[key]; ok {
		return old, false, nil
	}
	b, err := json.Marshal(record{key, val})
	if err != nil {
		return "", false, err
	}
	if err := sh.wal.Append(b); err != nil {
		return "", false, err
	}
	sh.primary[key] = val
	sh.replica[key] = val // synchronous replication; real ones often lag
	return val, true, nil
}

// SetPrimaryDown simulates losing (or restoring) a shard's primary.
func (s *ShardedStore) SetPrimaryDown(i int, down bool) {
	sh := s.shards[i]
	sh.mu.Lock()
	defer sh.mu.Unlock()
	sh.primaryDown = down
}

func (s *ShardedStore) Close() {
	for _, sh := range s.shards {
		sh.wal.Close()
	}
}

// TearLogs simulates a crash in the middle of an append by writing half a
// record to every shard's log.
func (s *ShardedStore) TearLogs() error {
	for _, sh := range s.shards {
		if err := sh.wal.WriteRaw([]byte{9, 0, 0, 0, 1}); err != nil {
			return err
		}
	}
	return nil
}

// --- LinkRepository ---

func (s *ShardedStore) Insert(l domain.Link) (bool, error) {
	b, err := json.Marshal(l)
	if err != nil {
		return false, err
	}
	_, stored, err := s.putIfAbsent("c:"+l.Code, string(b))
	return stored, err
}

func (s *ShardedStore) Find(code string) (l domain.Link, err error) {
	v, err := s.get("c:" + code)
	if err != nil {
		return l, err
	}
	err = json.Unmarshal([]byte(v), &l)
	return l, err
}

func (s *ShardedStore) Codes() []string {
	var out []string
	for _, sh := range s.shards {
		sh.mu.RLock()
		data := sh.primary
		if sh.primaryDown {
			data = sh.replica
		}
		for k := range data {
			if code, ok := strings.CutPrefix(k, "c:"); ok {
				out = append(out, code)
			}
		}
		sh.mu.RUnlock()
	}
	return out
}

// --- URLIndex ---

func (s *ShardedStore) Lookup(longURL string) (string, error) { return s.get("u:" + longURL) }

// Claim relies on the unique constraint: check and write are one atomic step.
func (s *ShardedStore) Claim(longURL, code string) (string, error) {
	winner, _, err := s.putIfAbsent("u:"+longURL, code)
	return winner, err
}
