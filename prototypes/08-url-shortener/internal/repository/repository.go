// Package repository is the persistence boundary. Services see only these
// interfaces; what sits behind them (files, shards, a real database) can change
// without touching business logic.
package repository

import "prototypes/08-url-shortener/internal/domain"

// LinkRepository stores links, keyed by code.
type LinkRepository interface {
	// Insert stores the link unless its code is taken.
	Insert(l domain.Link) (bool, error)
	Find(code string) (domain.Link, error)
	// Codes lists every code, to rebuild in-memory filters after a restart.
	Codes() []string
}

// URLIndex answers "has this long URL been shortened already?".
type URLIndex interface {
	Lookup(longURL string) (code string, err error)
	// Claim records code for longURL and returns the code that ended up stored,
	// which differs when somebody else claimed the URL first.
	Claim(longURL, code string) (winner string, err error)
}

// CounterRepository is the durable, central source of ID blocks.
type CounterRepository interface {
	// Lease reserves [from, from+size).
	Lease(size uint64) (from uint64, err error)
}

// StatsRepository aggregates click events (stands for a data warehouse).
type StatsRepository interface {
	Apply(c domain.Click)
	Get(code string) domain.LinkStats
}

// CodeTable is the minimal table the hash-based shortener needs.
type CodeTable interface {
	Get(code string) (longURL string, ok bool)
	Put(code, longURL string)
}

// MemoryCodeTable implements CodeTable.
type MemoryCodeTable map[string]string

func (m MemoryCodeTable) Get(code string) (string, bool) { v, ok := m[code]; return v, ok }
func (m MemoryCodeTable) Put(code, longURL string)       { m[code] = longURL }
