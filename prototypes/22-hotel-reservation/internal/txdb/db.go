// Package txdb is a tiny transactional database, standing in for MySQL: row
// locks, unique primary key, CHECK constraints, write-ahead log, change log.
package txdb

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// DB is a tiny transactional store standing in for MySQL. It offers exactly the
// features the chapter leans on: transactions, row locks, a unique primary key,
// CHECK constraints, a durable log and a change stream. Isolation is READ
// COMMITTED: a plain read sees the latest committed row and takes no lock, which
// is precisely what makes the double-booking race possible.

var ErrDuplicateKey = errors.New("duplicate primary key")

type DB struct {
	mu     sync.RWMutex // guards rows; held only for instants, never while waiting
	rows   map[string][]byte
	Locks  *LockManager
	wal    *WAL // nil = memory only
	Log    *ChangeLog
	checks []func(key string, row []byte) error
	nextTx atomic.Uint64
}

// New returns an in-memory database.
func New() *DB {
	return &DB{rows: map[string][]byte{}, Locks: NewLockManager(), Log: NewChangeLog()}
}

// Open is New plus recovery from (and durability to) a WAL file.
func Open(path string, fsync bool) (*DB, int, error) {
	db := New()
	wal, n, err := OpenWAL(path, fsync, db.apply)
	if err != nil {
		return nil, 0, err
	}
	db.wal = wal
	return db, n, nil
}

func (db *DB) apply(ws []write) {
	for _, w := range ws {
		db.rows[w.Key] = w.Val
	}
}

func (db *DB) AddCheck(c func(key string, row []byte) error) { db.checks = append(db.checks, c) }

// Close closes the log file.
func (db *DB) Close() error {
	if db.wal == nil {
		return nil
	}
	return db.wal.Close()
}

// CrashMidAppend simulates power loss while a record was being written.
func (db *DB) CrashMidAppend() error {
	if _, err := db.wal.f.WriteString("deadbeef [{half a rec"); err != nil {
		return err
	}
	return db.wal.Close()
}

// Scan returns committed keys with a prefix, sorted. (A real database would walk
// a B-tree index; a full scan is fine at demo size.)
func (db *DB) Scan(prefix string) []string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	var out []string
	for k := range db.rows {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

type Tx struct {
	db     *DB
	id     uint64
	writes map[string][]byte // private until commit
	order  []string
}

func (db *DB) Begin() *Tx {
	return &Tx{db: db, id: db.nextTx.Add(1), writes: map[string][]byte{}}
}

// Get is a plain SELECT: no lock, may be stale a microsecond later.
func (tx *Tx) Get(key string, out any) bool {
	raw, ok := tx.writes[key]
	if !ok {
		tx.db.mu.RLock()
		raw, ok = tx.db.rows[key]
		tx.db.mu.RUnlock()
	}
	if !ok {
		return false
	}
	return json.Unmarshal(raw, out) == nil
}

// GetForUpdate is SELECT ... FOR UPDATE: lock first, then read, so the value
// cannot change until this transaction ends.
func (tx *Tx) GetForUpdate(key string, out any) (bool, error) {
	if err := tx.db.Locks.Acquire(tx.id, key); err != nil {
		return false, err
	}
	return tx.Get(key, out), nil
}

// Put is UPDATE/upsert. Writing always locks the row (as InnoDB does) and the
// CHECK constraints see the new value before it is accepted.
func (tx *Tx) Put(key string, v any) error {
	if err := tx.db.Locks.Acquire(tx.id, key); err != nil {
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	for _, check := range tx.db.checks {
		if err := check(key, raw); err != nil {
			return err
		}
	}
	if _, seen := tx.writes[key]; !seen {
		tx.order = append(tx.order, key)
	}
	tx.writes[key] = raw
	return nil
}

// Insert enforces the unique primary key. The lock is taken BEFORE looking, so
// two concurrent inserts of one key serialise and the second sees the first.
func (tx *Tx) Insert(key string, v any) error {
	var existing json.RawMessage
	found, err := tx.GetForUpdate(key, &existing)
	if err != nil {
		return err
	}
	if found {
		return ErrDuplicateKey
	}
	return tx.Put(key, v)
}

func (tx *Tx) Commit() error {
	defer tx.db.Locks.ReleaseAll(tx.id)
	if len(tx.order) == 0 {
		return nil
	}
	ws := make([]write, len(tx.order))
	for i, k := range tx.order {
		ws[i] = write{k, tx.writes[k]}
	}
	db := tx.db
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.wal != nil {
		if err := db.wal.Append(ws); err != nil {
			return err
		}
	}
	db.apply(ws)
	db.Log.Append(ws) // same order as commits, like a binlog
	tx.order = nil
	return nil
}

// Rollback discards the buffered writes. Safe to defer after Commit.
func (tx *Tx) Rollback() {
	tx.writes, tx.order = map[string][]byte{}, nil
	tx.db.Locks.ReleaseAll(tx.id)
}
