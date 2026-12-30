package main

import (
	"errors"
	"slices"
)

// Txn is one row of a transaction feed; IDs increase with time.
type Txn struct {
	ID     int
	Amount int
}

// API stands in for a remote payments service that lists newest first.
type API struct {
	txns     []Txn // ascending ID
	Calls    int
	FailNext bool
}

var errUnavailable = errors.New("503 service unavailable")

func (a *API) Add(amount int) { a.txns = append(a.txns, Txn{len(a.txns) + 1, amount}) }

func (a *API) newestFirst() []Txn {
	out := slices.Clone(a.txns)
	slices.Reverse(out)
	return out
}

// ListByOffset is the naive API: "skip N rows". New rows shift everything.
func (a *API) ListByOffset(offset, limit int) []Txn {
	a.Calls++
	all := a.newestFirst()
	if offset >= len(all) {
		return nil
	}
	return all[offset:min(offset+limit, len(all))]
}

// ListAfter returns rows older than the cursor (0 = from the newest). The
// cursor names a row, not a position, so inserts cannot shift the page.
func (a *API) ListAfter(cursor, limit int) (page []Txn, hasMore bool, err error) {
	a.Calls++
	if a.FailNext {
		a.FailNext = false
		return nil, false, errUnavailable
	}
	for _, t := range a.newestFirst() {
		if cursor != 0 && t.ID >= cursor {
			continue
		}
		if len(page) == limit {
			return page, true, nil
		}
		page = append(page, t)
	}
	return page, false, nil
}
