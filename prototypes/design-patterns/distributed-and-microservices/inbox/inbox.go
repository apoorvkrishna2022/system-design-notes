package main

import (
	"errors"
	"sync"
)

type Message struct {
	ID, Wallet string
	Paise      int
}

var ErrCrash = errors.New("crashed before commit")

// WalletRepository keeps balances and the inbox in the SAME store so both
// change atomically.
type WalletRepository struct {
	mu       sync.Mutex
	balances map[string]int
	inbox    map[string]bool // message IDs already processed
}

func NewWalletRepository() *WalletRepository {
	return &WalletRepository{balances: map[string]int{}, inbox: map[string]bool{}}
}

func (r *WalletRepository) Balance(w string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.balances[w]
}

// ApplyNaive trusts the broker to deliver exactly once. It will not.
func (r *WalletRepository) ApplyNaive(m Message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.balances[m.Wallet] += m.Paise
}

// ApplyOnce checks the inbox, applies the effect and records the ID as one
// transaction. In SQL: INSERT the ID under a unique key, then UPDATE, COMMIT.
func (r *WalletRepository) ApplyOnce(m Message, crash bool) (applied bool, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.inbox[m.ID] {
		return false, nil
	}
	if crash {
		return false, ErrCrash // nothing was written; redelivery is safe
	}
	r.balances[m.Wallet] += m.Paise
	r.inbox[m.ID] = true
	return true, nil
}
