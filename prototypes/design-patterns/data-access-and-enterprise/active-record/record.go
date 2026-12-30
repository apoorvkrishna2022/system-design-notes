package main

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrInvalid  = errors.New("invalid email")
	ErrTaken    = errors.New("email already taken")
	ErrNotFound = errors.New("account not found")
)

// Table stands in for a database table with a unique index on email.
type Table struct {
	mu     sync.Mutex
	nextID int
	rows   map[int]accountRow
}

type accountRow struct {
	email    string
	failures int
}

func NewTable() *Table { return &Table{rows: map[int]accountRow{}} }

// Account is an active record: its fields are the columns, and it loads and
// saves itself. Data, rules and persistence live in one type.
type Account struct {
	ID       int
	Email    string
	Failures int // consecutive failed logins

	table *Table
}

func (t *Table) New(email string) *Account { return &Account{Email: email, table: t} }

func (t *Table) Find(id int) (*Account, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r, ok := t.rows[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &Account{ID: id, Email: r.email, Failures: r.failures, table: t}, nil
}

func (a *Account) Locked() bool { return a.Failures >= 3 }

// Save validates, then inserts or updates the row this object represents.
func (a *Account) Save() error {
	a.Email = strings.ToLower(strings.TrimSpace(a.Email))
	if !strings.Contains(a.Email, "@") {
		return ErrInvalid
	}
	t := a.table
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, r := range t.rows {
		if r.email == a.Email && id != a.ID {
			return ErrTaken
		}
	}
	if a.ID == 0 {
		t.nextID++
		a.ID = t.nextID
	}
	t.rows[a.ID] = accountRow{a.Email, a.Failures}
	return nil
}

func (a *Account) Delete() {
	a.table.mu.Lock()
	defer a.table.mu.Unlock()
	delete(a.table.rows, a.ID)
}

// RecordFailure is the safe way to increment: the database does the
// read-modify-write (UPDATE ... SET failures = failures + 1).
func (a *Account) RecordFailure() {
	t := a.table
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.rows[a.ID]
	r.failures++
	t.rows[a.ID] = r
	a.Failures = r.failures
}
