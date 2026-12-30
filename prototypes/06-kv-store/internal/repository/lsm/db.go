// Package lsm is a small log-structured merge-tree storage engine, the design
// behind the write path of Cassandra, LevelDB and RocksDB.
//
//	Put    -> commit log (disk, append) -> memtable (memory, sorted)
//	full   -> memtable flushed to an immutable SSTable, log emptied
//	Get    -> memtable -> newest SSTable ... oldest (Bloom filter first)
//	Compact-> merge SSTables, drop overwritten values and tombstones
package lsm

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"prototypes/06-kv-store/internal/skiplist"
)

// Options tunes the engine.
type Options struct {
	MemtableBytes int  // flush threshold (default 64 KiB)
	MaxTables     int  // compact when there are more SSTables (default 4)
	Sync          bool // fsync the commit log on every write
}

// Stats counts what the read and write paths did.
type Stats struct {
	Flushes, Compactions, Replayed       int
	MemtableKeys, SSTables               int
	BloomSkips, TableReads, MemtableHits int
}

// DB is one node's local storage.
type DB struct {
	mu       sync.Mutex
	dir      string
	opts     Options
	log      *wal
	mem      *skiplist.List[record]
	memBytes int
	tables   []*sstable // oldest first
	nextID   int
	stats    Stats
}

// Open recovers the database in dir: load SSTables, then replay the log.
func Open(dir string, opts Options) (*DB, error) {
	if opts.MemtableBytes <= 0 {
		opts.MemtableBytes = 64 << 10
	}
	if opts.MaxTables <= 0 {
		opts.MaxTables = 4
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	db := &DB{dir: dir, opts: opts, mem: skiplist.New[record]()}
	paths, err := filepath.Glob(filepath.Join(dir, "*.sst"))
	if err != nil {
		return nil, err
	}
	slices.Sort(paths) // zero-padded numbers: name order is age order
	for _, p := range paths {
		t, err := openSSTable(p)
		if err != nil {
			db.close()
			return nil, fmt.Errorf("open %s: %w", p, err)
		}
		db.tables = append(db.tables, t)
		fmt.Sscanf(filepath.Base(p), "%d.sst", &db.nextID)
	}
	db.log, db.stats.Replayed, err = openWAL(filepath.Join(dir, "commit.log"), opts.Sync, db.apply)
	if err != nil {
		db.close()
		return nil, err
	}
	return db, nil
}

// apply puts a record in the memtable and tracks its approximate size.
func (db *DB) apply(r record) {
	if old, replaced := db.mem.Put(r.key, r); replaced {
		db.memBytes += len(r.value) - len(old.value)
	} else {
		db.memBytes += len(r.key) + len(r.value)
	}
}

// Put stores a value.
func (db *DB) Put(key string, value []byte) error {
	return db.write(record{key: key, value: slices.Clone(value)})
}

// Delete writes a tombstone.
func (db *DB) Delete(key string) error { return db.write(record{key: key, deleted: true}) }

func (db *DB) write(r record) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.log.append(r); err != nil { // 1. durable first
		return err
	}
	db.apply(r) // 2. then visible
	if db.memBytes < db.opts.MemtableBytes {
		return nil
	}
	if err := db.flush(); err != nil { // 3. spill to disk when full
		return err
	}
	if len(db.tables) > db.opts.MaxTables {
		return db.compact()
	}
	return nil
}

// Get returns the newest value for key.
func (db *DB) Get(key string) ([]byte, bool, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if r, ok := db.mem.Get(key); ok {
		db.stats.MemtableHits++
		return slices.Clone(r.value), !r.deleted, nil
	}
	for i := len(db.tables) - 1; i >= 0; i-- { // newest first
		t := db.tables[i]
		if !t.filter.MayContain(key) {
			db.stats.BloomSkips++
			continue
		}
		db.stats.TableReads++
		r, ok, err := t.get(key)
		if err != nil {
			return nil, false, err
		}
		if ok {
			return r.value, !r.deleted, nil
		}
	}
	return nil, false, nil
}

// Scan returns every live key starting with prefix.
func (db *DB) Scan(prefix string) (map[string][]byte, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	merged := map[string]record{}
	take := func(r record) bool {
		if !strings.HasPrefix(r.key, prefix) {
			return r.key < prefix
		}
		merged[r.key] = r // later (newer) sources overwrite
		return true
	}
	for _, t := range db.tables {
		if err := t.scan(t.blockFor(prefix), func(r record, _ int) bool { return take(r) }); err != nil {
			return nil, err
		}
	}
	db.mem.From(prefix, func(_ string, r record) bool { return take(r) })
	out := map[string][]byte{}
	for k, r := range merged {
		if !r.deleted {
			out[k] = slices.Clone(r.value)
		}
	}
	return out, nil
}

// Flush forces the memtable to disk.
func (db *DB) Flush() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.flush()
}

func (db *DB) flush() error {
	if db.mem.Len() == 0 {
		return nil
	}
	recs := make([]record, 0, db.mem.Len())
	db.mem.From("", func(_ string, r record) bool { recs = append(recs, r); return true })
	t, err := db.newTable(recs)
	if err != nil {
		return err
	}
	db.tables = append(db.tables, t)
	db.mem, db.memBytes = skiplist.New[record](), 0
	db.stats.Flushes++
	return db.log.reset() // safe: the data now lives in the SSTable
}

func (db *DB) newTable(recs []record) (*sstable, error) {
	db.nextID++
	path := filepath.Join(db.dir, fmt.Sprintf("%08d.sst", db.nextID))
	if err := writeSSTable(path, recs); err != nil {
		return nil, err
	}
	return openSSTable(path)
}

// Compact merges all SSTables into one.
func (db *DB) Compact() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.compact()
}

// compact is a k-way merge of sorted files: repeatedly take the smallest head
// key; when several files hold it, the newest wins. Since every table takes
// part, tombstones can be dropped.
func (db *DB) compact() error {
	if len(db.tables) < 2 {
		return nil
	}
	heads := make([][]record, len(db.tables))
	for i, t := range db.tables {
		// A real engine streams these instead of loading them.
		if err := t.scan(0, func(r record, _ int) bool { heads[i] = append(heads[i], r); return true }); err != nil {
			return err
		}
	}
	var out []record
	for {
		best := -1
		for i := range heads {
			if len(heads[i]) > 0 && (best < 0 || heads[i][0].key <= heads[best][0].key) {
				best = i // "<=" lets a newer table win a tie
			}
		}
		if best < 0 {
			break
		}
		r := heads[best][0]
		for i := range heads {
			if len(heads[i]) > 0 && heads[i][0].key == r.key {
				heads[i] = heads[i][1:]
			}
		}
		if !r.deleted {
			out = append(out, r)
		}
	}
	merged, err := db.newTable(out)
	if err != nil {
		return err
	}
	// Remove oldest first: if we crash part way, the files left behind still
	// include any tombstone that was hiding something.
	for _, t := range db.tables {
		t.f.Close()
		if err := os.Remove(t.path); err != nil {
			return err
		}
	}
	db.tables = []*sstable{merged}
	db.stats.Compactions++
	return nil
}

// Stats returns a snapshot.
func (db *DB) Stats() Stats {
	db.mu.Lock()
	defer db.mu.Unlock()
	s := db.stats
	s.MemtableKeys, s.SSTables = db.mem.Len(), len(db.tables)
	return s
}

// Close releases file handles WITHOUT flushing the memtable, which is exactly
// what a crashed process leaves behind. The next Open replays the log.
func (db *DB) Close() {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.close()
}

func (db *DB) close() {
	for _, t := range db.tables {
		t.f.Close()
	}
	db.tables = nil
	if db.log != nil {
		db.log.f.Close()
	}
}
