package main

import (
	"encoding/csv"
	"errors"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sync"
)

var ErrNotFound = errors.New("token not found")

// Token is a push-notification device registration: one row of one table.
type Token struct {
	Value, UserID, Platform string
}

// DeviceTokenDAO exposes the table's operations (insert, select, delete) and
// hides how to reach the data source. It is shaped by the storage, not by a
// domain concept.
type DeviceTokenDAO interface {
	Upsert(t Token) error
	Get(value string) (Token, error)
	ListByUser(userID string) ([]Token, error)
	Delete(value string) error
}

type MemoryDAO struct {
	mu   sync.Mutex
	rows map[string]Token
}

func NewMemoryDAO() *MemoryDAO { return &MemoryDAO{rows: map[string]Token{}} }

func (d *MemoryDAO) Upsert(t Token) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.rows[t.Value] = t
	return nil
}

func (d *MemoryDAO) Get(v string) (Token, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	t, ok := d.rows[v]
	if !ok {
		return t, ErrNotFound
	}
	return t, nil
}

func (d *MemoryDAO) ListByUser(user string) ([]Token, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []Token
	for _, k := range slices.Sorted(maps.Keys(d.rows)) {
		if t := d.rows[k]; t.UserID == user {
			out = append(out, t)
		}
	}
	return out, nil
}

func (d *MemoryDAO) Delete(v string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.rows, v)
	return nil
}

// CSVDAO is the same table kept in a CSV file, so data survives a restart.
type CSVDAO struct {
	mu    sync.Mutex
	path  string
	cache *MemoryDAO
}

func OpenCSVDAO(path string) (*CSVDAO, error) {
	d := &CSVDAO{path: path, cache: NewMemoryDAO()}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		if len(r) != 3 {
			return nil, errors.New("corrupt token file")
		}
		d.cache.rows[r[0]] = Token{r[0], r[1], r[2]}
	}
	return d, nil
}

func (d *CSVDAO) Get(v string) (Token, error)          { return d.cache.Get(v) }
func (d *CSVDAO) ListByUser(u string) ([]Token, error) { return d.cache.ListByUser(u) }

func (d *CSVDAO) Upsert(t Token) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cache.Upsert(t)
	return d.flush()
}

func (d *CSVDAO) Delete(v string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cache.Delete(v)
	return d.flush()
}

// flush rewrites the file and renames it into place. O(rows) per write: fine
// for a teaching table, not for production.
func (d *CSVDAO) flush() error {
	f, err := os.Create(d.path + ".tmp")
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	d.cache.mu.Lock()
	for _, k := range slices.Sorted(maps.Keys(d.cache.rows)) {
		t := d.cache.rows[k]
		w.Write([]string{t.Value, t.UserID, t.Platform})
	}
	d.cache.mu.Unlock()
	w.Flush()
	if err := errors.Join(w.Error(), f.Close()); err != nil {
		return err
	}
	return os.Rename(d.path+".tmp", d.path)
}
