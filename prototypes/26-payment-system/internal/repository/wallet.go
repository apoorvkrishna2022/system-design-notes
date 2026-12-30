package repository

import (
	"errors"
	"maps"
	"sync"

	"prototypes/26-payment-system/internal/domain"
)

// WalletRepository keeps a balance per seller.
type WalletRepository interface {
	// Apply changes a balance once per opID; balances may not go negative.
	Apply(opID, seller string, delta domain.Cents) error
	Balances() map[string]domain.Cents
}

// MemoryWallet stands for the wallet service's database.
type MemoryWallet struct {
	mu       sync.Mutex
	balances map[string]domain.Cents
	applied  map[string]bool
	down     bool
}

var _ WalletRepository = (*MemoryWallet)(nil)

// NewMemoryWallet returns an empty wallet.
func NewMemoryWallet() *MemoryWallet {
	return &MemoryWallet{balances: map[string]domain.Cents{}, applied: map[string]bool{}}
}

// SetDown simulates an outage.
func (w *MemoryWallet) SetDown(down bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.down = down
}

// Apply is idempotent on opID.
func (w *MemoryWallet) Apply(opID, seller string, delta domain.Cents) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.down {
		return errors.New("wallet service unavailable")
	}
	if w.applied[opID] {
		return nil
	}
	if w.balances[seller]+delta < 0 {
		return domain.ErrInsufficient
	}
	w.applied[opID] = true
	w.balances[seller] += delta
	return nil
}

// Balances returns a copy.
func (w *MemoryWallet) Balances() map[string]domain.Cents {
	w.mu.Lock()
	defer w.mu.Unlock()
	return maps.Clone(w.balances)
}
