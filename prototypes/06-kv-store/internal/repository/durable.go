package repository

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository/lsm"
)

// Keys inside the engine are namespaced.
const (
	dataPrefix = "d/" // replicas this node owns
	hintPrefix = "h/" // held for another node: h/<target>/<key>
	seqKey     = "m/seq"
)

// DurableStore gives each node a directory with its own LSM engine.
type DurableStore struct {
	dir  string
	opts lsm.Options
}

// NewDurableStore keeps node data under dir, which Close removes.
func NewDurableStore(dir string, opts lsm.Options) DurableStore { return DurableStore{dir, opts} }

// Open recovers a node's engine from disk.
func (s DurableStore) Open(node string) (ReplicaRepository, error) {
	db, err := lsm.Open(filepath.Join(s.dir, node), s.opts)
	if err != nil {
		return nil, err
	}
	return &durable{db: db}, nil
}

// Destroy deletes a node's directory.
func (s DurableStore) Destroy(node string) error { return os.RemoveAll(filepath.Join(s.dir, node)) }

// Durable is true.
func (DurableStore) Durable() bool { return true }

// Close removes all data.
func (s DurableStore) Close() error { return os.RemoveAll(s.dir) }

type durable struct {
	mu sync.Mutex // makes read-modify-write one step
	db *lsm.DB
}

func (d *durable) load(k string) ([]domain.Version, error) {
	raw, ok, err := d.db.Get(k)
	if err != nil || !ok {
		return nil, err
	}
	var vs []domain.Version
	return vs, json.Unmarshal(raw, &vs)
}

func (d *durable) merge(k string, incoming []domain.Version) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	have, err := d.load(k)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(domain.Reconcile(have, incoming))
	if err != nil {
		return err
	}
	return d.db.Put(k, raw)
}

func (d *durable) Load(key string) ([]domain.Version, error) { return d.load(dataPrefix + key) }

func (d *durable) Merge(key string, vs []domain.Version) error { return d.merge(dataPrefix+key, vs) }

func (d *durable) LoadHint(target, key string) ([]domain.Version, error) {
	return d.load(hintPrefix + target + "/" + key)
}

func (d *durable) MergeHint(target, key string, vs []domain.Version) error {
	return d.merge(hintPrefix+target+"/"+key, vs)
}

func (d *durable) DeleteHint(target, key string) error {
	return d.db.Delete(hintPrefix + target + "/" + key)
}

// scan decodes every entry under prefix, with the prefix stripped.
func (d *durable) scan(prefix string) (map[string][]domain.Version, error) {
	raw, err := d.db.Scan(prefix)
	if err != nil {
		return nil, err
	}
	out := map[string][]domain.Version{}
	for k, b := range raw {
		var vs []domain.Version
		if err := json.Unmarshal(b, &vs); err != nil {
			return nil, err
		}
		out[strings.TrimPrefix(k, prefix)] = vs
	}
	return out, nil
}

func (d *durable) All() (map[string][]domain.Version, error) { return d.scan(dataPrefix) }

func (d *durable) Hints() ([]domain.Hint, error) {
	found, err := d.scan(hintPrefix)
	if err != nil {
		return nil, err
	}
	var out []domain.Hint
	for _, k := range slices.Sorted(maps.Keys(found)) {
		target, key, _ := strings.Cut(k, "/")
		out = append(out, domain.Hint{Target: target, Key: key, Versions: found[k]})
	}
	return out, nil
}

func (d *durable) NextSequence(floor uint64) (uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	raw, _, err := d.db.Get(seqKey)
	if err != nil {
		return 0, err
	}
	last, _ := strconv.ParseUint(string(raw), 10, 64) // absent = 0
	next := max(last, floor) + 1
	return next, d.db.Put(seqKey, []byte(strconv.FormatUint(next, 10)))
}

func (d *durable) Close() { d.db.Close() }
