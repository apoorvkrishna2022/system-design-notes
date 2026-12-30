package repository

import (
	"maps"
	"slices"
)

// Account is a user's wallet. Held amounts back open orders and cannot be spent
// twice.
type Account struct {
	Cash       int64            `json:"cash_cents"`
	HeldCash   int64            `json:"held_cash_cents"`
	Shares     map[string]int64 `json:"shares"`
	HeldShares map[string]int64 `json:"held_shares"`
	Volume     map[string]int64 `json:"volume_today"` // for the risk limit
	Day        int64            `json:"-"`
}

// Accounts stores wallets. The single-threaded core is the only writer.
type Accounts interface {
	// Get returns the account, creating an empty one.
	Get(user string) *Account
	Users() []string
}

// MemoryAccounts keeps wallets in a map.
type MemoryAccounts struct{ m map[string]*Account }

var _ Accounts = (*MemoryAccounts)(nil)

// NewMemoryAccounts returns an empty store.
func NewMemoryAccounts() *MemoryAccounts { return &MemoryAccounts{m: map[string]*Account{}} }

// Get returns or creates.
func (s *MemoryAccounts) Get(user string) *Account {
	a, ok := s.m[user]
	if !ok {
		a = &Account{Shares: map[string]int64{}, HeldShares: map[string]int64{}, Volume: map[string]int64{}}
		s.m[user] = a
	}
	return a
}

// Users lists account names in a stable order.
func (s *MemoryAccounts) Users() []string { return slices.Sorted(maps.Keys(s.m)) }
