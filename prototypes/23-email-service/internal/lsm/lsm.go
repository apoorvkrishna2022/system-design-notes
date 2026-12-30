// Package lsm is a log-structured merge tree: the write-optimised storage the
// chapter suggests (Bigtable, Cassandra, RocksDB).
//
//	write:  append to a log (durability), then insert into a sorted memtable.
//	flush:  a full memtable becomes an immutable sorted file (SSTable), written
//	        sequentially, with no in-place updates.
//	read:   memtable first, then files newest to oldest; bloom filters skip
//	        files that cannot hold the key.
//	compact: merge files into one, dropping overwritten and deleted data.
package lsm

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"prototypes/23-email-service/internal/hashfn"
)

// KV is one write; a nil V deletes the key.
type KV struct {
	K string
	V []byte
}

type Stats struct {
	Flushes, Compactions, Files int
	TableReads                  int // SSTable lookups made by Get
	BloomSkips                  int // lookups avoided
}

type sstable struct {
	f     *os.File
	keys  []string // sorted; real engines keep a sparse index, one key per block
	off   []int64
	size  []int // -1 = tombstone
	bloom *bloom
}

type DB struct {
	mu           sync.RWMutex
	dir          string
	mem          *skipList
	wal          *os.File
	tables       []*sstable // newest first
	flushAt      int
	nextFile     int
	DisableBloom bool // for the demo's comparison; set before use
	statMu       sync.Mutex
	stats        Stats
}

// record: [uvarint keyLen][key][uvarint valLen+1, 0 = tombstone][val]
func appendRecord(b []byte, kv KV) []byte {
	b = binary.AppendUvarint(b, uint64(len(kv.K)))
	b = append(b, kv.K...)
	if kv.V == nil {
		return binary.AppendUvarint(b, 0)
	}
	b = binary.AppendUvarint(b, uint64(len(kv.V))+1)
	return append(b, kv.V...)
}

func readRecord(b []byte) (kv KV, rest []byte, ok bool) {
	n, w := binary.Uvarint(b)
	if w <= 0 || n > uint64(len(b)-w) {
		return kv, nil, false
	}
	kv.K, b = string(b[w:w+int(n)]), b[w+int(n):]
	n, w = binary.Uvarint(b)
	if w <= 0 || (n > 0 && n-1 > uint64(len(b)-w)) {
		return kv, nil, false
	}
	b = b[w:]
	if n > 0 {
		kv.V, b = append([]byte{}, b[:n-1]...), b[n-1:]
	}
	return kv, b, true
}

// Open loads existing SSTables and replays the write-ahead log.
func Open(dir string, flushAt int) (*DB, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	db := &DB{dir: dir, mem: newSkipList(), flushAt: flushAt}
	files, err := filepath.Glob(filepath.Join(dir, "*.sst"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files) // oldest first
	for _, path := range files {
		t, err := openTable(path)
		if err != nil {
			return nil, err
		}
		db.tables = append([]*sstable{t}, db.tables...)
		n, _ := strconv.Atoi(strings.TrimSuffix(filepath.Base(path), ".sst"))
		db.nextFile = max(db.nextFile, n+1)
	}
	db.wal, err = os.OpenFile(filepath.Join(dir, "wal"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(db.wal)
	if err != nil {
		return nil, err
	}
	// Each batch is [len u32][checksum u64][records]; stop at a torn tail.
	good := 0
	for len(data)-good >= 12 {
		n := int(binary.BigEndian.Uint32(data[good:]))
		if n > len(data)-good-12 {
			break
		}
		body := data[good+12 : good+12+n]
		if hashfn.FNV1a(body) != binary.BigEndian.Uint64(data[good+4:]) {
			break
		}
		for len(body) > 0 {
			kv, rest, ok := readRecord(body)
			if !ok {
				break
			}
			db.mem.put(kv.K, kv.V)
			body = rest
		}
		good += 12 + n
	}
	if err := db.wal.Truncate(int64(good)); err != nil {
		return nil, err
	}
	_, err = db.wal.Seek(int64(good), io.SeekStart)
	return db, err
}

// Write applies a batch atomically: one log record, then the memtable.
// (A production store also fsyncs, grouping many commits per fsync.)
func (db *DB) Write(batch ...KV) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	var body []byte
	for _, kv := range batch {
		body = appendRecord(body, kv)
	}
	rec := binary.BigEndian.AppendUint32(nil, uint32(len(body)))
	rec = binary.BigEndian.AppendUint64(rec, hashfn.FNV1a(body))
	if _, err := db.wal.Write(append(rec, body...)); err != nil {
		return err
	}
	for _, kv := range batch {
		db.mem.put(kv.K, kv.V)
	}
	if db.mem.size >= db.flushAt {
		return db.flush()
	}
	return nil
}

// writeTable writes sorted records to a new file (temp + rename, so a crash
// never leaves a half-written table behind).
func (db *DB) writeTable(sorted []KV) (*sstable, error) {
	path := filepath.Join(db.dir, fmt.Sprintf("%06d.sst", db.nextFile))
	db.nextFile++
	f, err := os.Create(path + ".tmp")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, kv := range sorted {
		if _, err := w.Write(appendRecord(nil, kv)); err != nil {
			return nil, err
		}
	}
	if err := w.Flush(); err != nil {
		return nil, err
	}
	if err := f.Sync(); err != nil {
		return nil, err
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return nil, err
	}
	return openTable(path)
}

func openTable(path string) (*sstable, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	t := &sstable{f: f}
	for rest := data; len(rest) > 0; {
		kv, next, ok := readRecord(rest)
		if !ok {
			return nil, fmt.Errorf("corrupt table %s", path)
		}
		size := -1
		if kv.V != nil {
			size = len(kv.V)
		}
		t.keys = append(t.keys, kv.K)
		t.off = append(t.off, int64(len(data)-len(next)-max(size, 0)))
		t.size = append(t.size, size)
		rest = next
	}
	t.bloom = newBloom(len(t.keys))
	for _, k := range t.keys {
		t.bloom.add(k)
	}
	return t, nil
}

func (t *sstable) value(i int) []byte {
	if t.size[i] < 0 {
		return nil
	}
	v := make([]byte, t.size[i])
	if _, err := t.f.ReadAt(v, t.off[i]); err != nil {
		return nil
	}
	return v
}

func (db *DB) flush() error {
	var all []KV
	for n := db.mem.seek(""); n != nil; n = n.next[0] {
		all = append(all, KV{n.key, n.val})
	}
	t, err := db.writeTable(all)
	if err != nil {
		return err
	}
	db.tables = append([]*sstable{t}, db.tables...)
	db.mem = newSkipList()
	db.stats.Flushes++
	if err := db.wal.Truncate(0); err != nil { // the data is safe in the table now
		return err
	}
	if _, err := db.wal.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if len(db.tables) > 4 {
		return db.compact()
	}
	return nil
}

// compact merges every table into one. Because that includes the oldest table,
// tombstones can be dropped: nothing older is left for them to hide.
func (db *DB) compact() error {
	var live []KV
	for _, kv := range merge(db.tables, nil, "") {
		if kv.V != nil {
			live = append(live, kv)
		}
	}
	t, err := db.writeTable(live)
	if err != nil {
		return err
	}
	old := db.tables
	db.tables = []*sstable{t}
	// Remove the oldest first: if we crash halfway, what is left still has every
	// tombstone that is newer than the data it hides.
	for _, o := range slices.Backward(old) {
		o.f.Close()
		os.Remove(o.f.Name())
	}
	db.stats.Compactions++
	return nil
}

// merge combines tables and memtable (may be nil) for one key prefix; the newest
// version of each key wins. Real engines stream a k-way merge; collecting into a
// map and sorting is simpler to read and fine at this size.
func merge(tables []*sstable, mem *skipList, prefix string) []KV {
	seen := map[string][]byte{}
	for i := len(tables) - 1; i >= 0; i-- { // oldest first, newer overwrite
		t := tables[i]
		for j := sort.SearchStrings(t.keys, prefix); j < len(t.keys) && strings.HasPrefix(t.keys[j], prefix); j++ {
			seen[t.keys[j]] = t.value(j)
		}
	}
	if mem != nil {
		for n := mem.seek(prefix); n != nil && strings.HasPrefix(n.key, prefix); n = n.next[0] {
			seen[n.key] = n.val
		}
	}
	out := make([]KV, 0, len(seen))
	for k, v := range seen {
		out = append(out, KV{k, v})
	}
	slices.SortFunc(out, func(a, b KV) int { return strings.Compare(a.K, b.K) })
	return out
}

func (db *DB) Get(key string) ([]byte, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if n := db.mem.seek(key); n != nil && n.key == key {
		return n.val, n.val != nil
	}
	for _, t := range db.tables {
		if !db.DisableBloom && !t.bloom.mayContain(key) {
			db.count(&db.stats.BloomSkips)
			continue
		}
		db.count(&db.stats.TableReads)
		if i := sort.SearchStrings(t.keys, key); i < len(t.keys) && t.keys[i] == key {
			v := t.value(i)
			return v, v != nil
		}
	}
	return nil, false
}

func (db *DB) count(c *int) {
	db.statMu.Lock()
	*c++
	db.statMu.Unlock()
}

// Scan returns live entries with a prefix, in key order.
func (db *DB) Scan(prefix string) []KV {
	db.mu.RLock()
	defer db.mu.RUnlock()
	all := merge(db.tables, db.mem, prefix)
	live := all[:0]
	for _, kv := range all {
		if kv.V != nil {
			live = append(live, kv)
		}
	}
	return live
}

func (db *DB) Stats() Stats {
	db.mu.RLock()
	defer db.mu.RUnlock()
	db.statMu.Lock()
	defer db.statMu.Unlock()
	s := db.stats
	s.Files = len(db.tables)
	return s
}

func (db *DB) Close() {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.wal.Close()
	for _, t := range db.tables {
		t.f.Close()
	}
}
