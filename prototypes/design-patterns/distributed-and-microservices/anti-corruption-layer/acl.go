package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Customer is OUR model. Nothing about the legacy format appears here.
type Customer struct {
	ID, FirstName, LastName string
	Active                  bool
	BalancePaise            int
	Born                    time.Time
}

// CustomerRepository is the interface the domain owns.
type CustomerRepository interface {
	Find(id string) (Customer, error)
}

// LegacyAdapter is the anti-corruption layer: the only code that knows the old
// format. When the CRM is replaced, only this file is deleted.
type LegacyAdapter struct{ CRM LegacyCRM }

func (a LegacyAdapter) Find(id string) (Customer, error) {
	rec, err := a.CRM.FetchRec(id)
	if err != nil {
		return Customer{}, err
	}
	// Validate at the border so bad data never enters the domain.
	if len(rec) != 45 {
		return Customer{}, fmt.Errorf("legacy record %s: length %d, want 45", id, len(rec))
	}
	last, first, ok := strings.Cut(strings.TrimSpace(rec[6:26]), ",")
	if !ok {
		return Customer{}, fmt.Errorf("legacy record %s: bad name", id)
	}
	status := rec[26]
	if status != 'A' && status != 'X' {
		return Customer{}, fmt.Errorf("legacy record %s: unknown status %q", id, status)
	}
	bal, err := strconv.Atoi(rec[27:36])
	if err != nil {
		return Customer{}, fmt.Errorf("legacy record %s: balance: %w", id, err)
	}
	if rec[36] == '-' {
		bal = -bal
	}
	born, err := time.Parse("02012006", rec[37:45])
	if err != nil {
		return Customer{}, fmt.Errorf("legacy record %s: birth date: %w", id, err)
	}
	return Customer{ID: id, FirstName: first, LastName: last, Active: status == 'A', BalancePaise: bal, Born: born}, nil
}

// CanBorrow is domain logic: readable because the model is clean.
func CanBorrow(r CustomerRepository, id string) (bool, error) {
	c, err := r.Find(id)
	if err != nil {
		return false, err
	}
	return c.Active && c.BalancePaise >= 0, nil
}
