package repository

import (
	"encoding/json"
	"maps"
	"slices"
	"sync"

	"prototypes/26-payment-system/internal/domain"
)

// LedgerRepository stores balanced, append-only transactions.
type LedgerRepository interface {
	// Append stores t, or returns domain.ErrDuplicate / domain.ErrUnbalanced.
	Append(t domain.Txn) error
	Get(id string) (domain.Txn, bool)
	All() []domain.Txn
	Balances() map[string]domain.Cents
}

// FileLedger keeps balances in memory and every transaction in a journal file.
type FileLedger struct {
	mu       sync.Mutex
	txns     []domain.Txn
	byID     map[string]int
	balances map[string]domain.Cents
	journal  *Journal
}

var _ LedgerRepository = (*FileLedger)(nil)

// OpenFileLedger rebuilds the ledger from its journal.
func OpenFileLedger(path string) (*FileLedger, error) {
	l := &FileLedger{byID: map[string]int{}, balances: map[string]domain.Cents{}}
	j, err := OpenJournal(path, func(b []byte) error {
		var t domain.Txn
		if err := json.Unmarshal(b, &t); err != nil {
			return err
		}
		l.apply(t)
		return nil
	})
	l.journal = j
	return l, err
}

// Append validates, persists and then applies a transaction.
func (l *FileLedger) Append(t domain.Txn) error {
	if err := t.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.byID[t.ID]; ok { // stands for a unique index on txn id
		return domain.ErrDuplicate
	}
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	if err := l.journal.Append(b); err != nil { // durable before visible
		return err
	}
	l.apply(t)
	return nil
}

func (l *FileLedger) apply(t domain.Txn) {
	l.byID[t.ID] = len(l.txns)
	l.txns = append(l.txns, t)
	for _, e := range t.Entries {
		l.balances[e.Account] += e.Amount
	}
}

// Get returns a transaction by id.
func (l *FileLedger) Get(id string) (domain.Txn, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i, ok := l.byID[id]; ok {
		return l.txns[i], true
	}
	return domain.Txn{}, false
}

// All returns every transaction in posting order.
func (l *FileLedger) All() []domain.Txn {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.txns)
}

// Balances returns the balance of every account.
func (l *FileLedger) Balances() map[string]domain.Cents {
	l.mu.Lock()
	defer l.mu.Unlock()
	return maps.Clone(l.balances)
}

// Close closes the journal.
func (l *FileLedger) Close() error { return l.journal.Close() }
