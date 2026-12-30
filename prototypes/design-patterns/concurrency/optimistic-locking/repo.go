package main

import (
	"errors"
	"sync"
)

var (
	ErrConflict     = errors.New("version conflict")
	ErrInsufficient = errors.New("insufficient funds")
)

type Account struct {
	Cents   int64
	Version int
}

// AccountRepo stands for one database row. Its lock covers only the single
// read or write, like a database statement, not your business logic.
type AccountRepo struct {
	mu  sync.Mutex
	row Account
}

func (r *AccountRepo) Load() Account {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.row
}

// SaveBlind is last-write-wins: the source of lost updates.
func (r *AccountRepo) SaveBlind(a Account) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.row = a
}

// Save is compare-and-swap. In SQL:
//
//	UPDATE accounts SET cents=?, version=version+1 WHERE id=? AND version=?
//
// and "0 rows affected" means conflict.
func (r *AccountRepo) Save(a Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if a.Version != r.row.Version {
		return ErrConflict
	}
	a.Version++
	r.row = a
	return nil
}

// Withdraw reads, decides, and writes; on conflict it starts again from a
// FRESH read, so the balance check is never made against stale data.
// think stands for the time the business logic takes.
func Withdraw(r *AccountRepo, cents int64, attempts int, think func()) (conflicts int, err error) {
	for range attempts {
		a := r.Load()
		if a.Cents < cents {
			return conflicts, ErrInsufficient
		}
		think()
		a.Cents -= cents
		if err = r.Save(a); err == nil {
			return conflicts, nil
		}
		conflicts++
	}
	return conflicts, err
}
