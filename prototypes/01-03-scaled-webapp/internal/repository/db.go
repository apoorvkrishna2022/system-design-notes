package repository

import (
	"bufio"
	"fmt"
	"os"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/hashring"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"strings"
	"sync"
)

// DB is one database server (stands in for MySQL / PostgreSQL).
// Every write is first appended to a log file (WAL) and fsync-free flushed,
// then applied to the in-memory table. The same log is what replicas copy.
type DB struct {
	Name string
	m    *machine.Machine

	mu    sync.RWMutex
	table map[string][]domain.Post // user -> posts, oldest first
	seen  map[string]bool          // post IDs, so re-applying a record is harmless
	log   []domain.Post            // in-memory copy of the WAL, for replication
	lsn   int                      // highest LSN applied
	wal   *os.File
	dead  bool
	Reads int
}

func NewDB(name string, m *machine.Machine, walPath string) (*DB, error) {
	db := &DB{Name: name, m: m, table: map[string][]domain.Post{}, seen: map[string]bool{}}
	if walPath != "" {
		f, err := os.OpenFile(walPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		db.wal = f
	}
	return db, nil
}

// encodeRecord writes "checksum<TAB>lsn<TAB>id<TAB>user<TAB>text". The
// checksum lets recovery detect a half-written last line after a crash.
func encodeRecord(p domain.Post) string {
	clean := strings.NewReplacer("\t", " ", "\n", " ")
	body := fmt.Sprintf("%d\t%s\t%s\t%s", p.LSN, clean.Replace(p.ID), clean.Replace(p.User), clean.Replace(p.Text))
	return fmt.Sprintf("%x\t%s\n", hashring.Hash64(body), body)
}

// ReadWAL replays a log file, stopping at the first corrupt record.
func ReadWAL(path string) ([]domain.Post, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []domain.Post
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		sum, body, ok := strings.Cut(sc.Text(), "\t")
		if !ok || sum != fmt.Sprintf("%x", hashring.Hash64(body)) {
			break
		}
		f := strings.SplitN(body, "\t", 4)
		if len(f) != 4 {
			break
		}
		p := domain.Post{ID: f[1], User: f[2], Text: f[3]}
		if _, err := fmt.Sscan(f[0], &p.LSN); err != nil {
			break
		}
		out = append(out, p)
	}
	return out, sc.Err()
}

// Write is used on a primary: assign the next LSN, log, then apply.
func (db *DB) Write(p domain.Post) (int, error) {
	db.m.Run(machine.DBWrite)
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.dead {
		return 0, fmt.Errorf("%s is down", db.Name)
	}
	p.LSN = db.lsn + 1
	return p.LSN, db.applyLocked(p)
}

func (db *DB) applyLocked(p domain.Post) error {
	if db.wal != nil {
		if _, err := db.wal.WriteString(encodeRecord(p)); err != nil {
			return err // not durable, so not applied
		}
	}
	db.lsn = max(db.lsn, p.LSN)
	db.log = append(db.log, p)
	if !db.seen[p.ID] {
		db.seen[p.ID] = true
		db.table[p.User] = append(db.table[p.User], p)
	}
	return nil
}

// Read returns a user's latest posts, newest first.
func (db *DB) Read(user string, limit, _ int) []domain.Post {
	db.m.Run(machine.DBRead)
	db.mu.Lock()
	defer db.mu.Unlock()
	db.Reads++
	rows := db.table[user]
	var out []domain.Post
	for i := len(rows) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, rows[i])
	}
	return out
}

func (db *DB) LSN() int       { db.mu.RLock(); defer db.mu.RUnlock(); return db.lsn }
func (db *DB) Alive() bool    { db.mu.RLock(); defer db.mu.RUnlock(); return !db.dead }
func (db *DB) Kill()          { db.mu.Lock(); defer db.mu.Unlock(); db.dead = true }
func (db *DB) ReadCount() int { db.mu.RLock(); defer db.mu.RUnlock(); return db.Reads }

// logFrom returns records after position i (what a replica asks for).
func (db *DB) logFrom(i int) []domain.Post {
	db.mu.RLock()
	defer db.mu.RUnlock()
	if db.dead || i >= len(db.log) {
		return nil
	}
	return append([]domain.Post(nil), db.log[i:]...)
}

func (db *DB) Close() {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.wal != nil {
		db.wal.Close()
		db.wal = nil
	}
}

// Seed inserts rows without paying simulated latency (test and demo data).
func (db *DB) Seed(posts []domain.Post) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, p := range posts {
		p.LSN = db.lsn + 1
		db.applyLocked(p)
	}
}
