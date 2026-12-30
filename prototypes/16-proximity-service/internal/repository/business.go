// Package repository holds the storage behind each aggregate: an interface and
// its in-memory implementations, standing in for MySQL and Redis.
package repository

import (
	"sync"

	"prototypes/16-proximity-service/internal/domain"
)

// BusinessRepository is the business table plus its change log. The Business
// service writes; search servers replay the log to catch up.
type BusinessRepository interface {
	Upsert(b domain.Business) domain.Business // ID 0 means insert
	Delete(id int) bool
	Get(id int) (domain.Business, bool)
	ChangesSince(offset int) []domain.Change
}

// MemoryBusinesses stands for a MySQL primary and its binlog.
type MemoryBusinesses struct {
	mu     sync.Mutex
	rows   map[int]domain.Business
	log    []domain.Change
	nextID int
}

func NewMemoryBusinesses() *MemoryBusinesses {
	return &MemoryBusinesses{rows: map[int]domain.Business{}, nextID: 1}
}

func (d *MemoryBusinesses) Upsert(b domain.Business) domain.Business {
	d.mu.Lock()
	defer d.mu.Unlock()
	if b.ID == 0 {
		b.ID = d.nextID
	}
	d.nextID = max(d.nextID, b.ID+1)
	d.rows[b.ID] = b
	d.log = append(d.log, domain.Change{Business: b})
	return b
}

func (d *MemoryBusinesses) Delete(id int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	b, ok := d.rows[id]
	if ok {
		delete(d.rows, id)
		d.log = append(d.log, domain.Change{Business: b, Deleted: true})
	}
	return ok
}

func (d *MemoryBusinesses) Get(id int) (domain.Business, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	b, ok := d.rows[id]
	return b, ok
}

func (d *MemoryBusinesses) ChangesSince(offset int) []domain.Change {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]domain.Change(nil), d.log[offset:]...)
}
