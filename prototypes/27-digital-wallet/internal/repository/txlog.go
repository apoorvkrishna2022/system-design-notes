package repository

import (
	"cmp"
	"slices"
	"sync"

	"prototypes/27-digital-wallet/internal/domain"
)

// TxLog is the coordinator's durable memory of every global transaction.
type TxLog interface {
	// Claim inserts r unless its id exists, and returns the stored record.
	Claim(r domain.Record) (stored domain.Record, existed bool)
	Save(r domain.Record)
	Get(id string) (domain.Record, bool)
	Unfinished() []domain.Record
}

// MemoryTxLog stands for a replicated table: it outlives any coordinator.
type MemoryTxLog struct {
	mu   sync.Mutex
	recs map[string]domain.Record
}

var _ TxLog = (*MemoryTxLog)(nil)

// NewMemoryTxLog returns an empty log.
func NewMemoryTxLog() *MemoryTxLog { return &MemoryTxLog{recs: map[string]domain.Record{}} }

// Claim is the atomic idempotency check.
func (l *MemoryTxLog) Claim(r domain.Record) (domain.Record, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if old, ok := l.recs[r.ID]; ok {
		return old, true
	}
	l.recs[r.ID] = r
	return r, false
}

// Save overwrites a record.
func (l *MemoryTxLog) Save(r domain.Record) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.recs[r.ID] = r
}

// Get reads a record.
func (l *MemoryTxLog) Get(id string) (domain.Record, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.recs[id]
	return r, ok
}

// Unfinished lists transactions that still need work, ordered by id.
func (l *MemoryTxLog) Unfinished() (out []domain.Record) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, r := range l.recs {
		if !r.Finished() {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b domain.Record) int { return cmp.Compare(a.ID, b.ID) })
	return
}
