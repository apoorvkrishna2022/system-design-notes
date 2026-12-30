package main

import "errors"

var (
	ErrFunds  = errors.New("insufficient funds")
	ErrFrozen = errors.New("account frozen")
	ErrAmount = errors.New("amount must be positive")
)

type Row struct {
	Cents     int64
	Overdraft int64
	Frozen    bool
}

// The TRANSACTION SCRIPT style: one procedure per request, top to bottom.
// Easy to read; shared rules must be repeated in every script.
func withdrawScript(db map[string]*Row, id string, cents int64) error {
	r := db[id]
	if cents <= 0 {
		return ErrAmount
	}
	if r.Frozen {
		return ErrFrozen
	}
	if r.Cents+r.Overdraft < cents {
		return ErrFunds
	}
	r.Cents -= cents
	return nil
}

// chargeFeeScript was added later and repeats only some of the rules.
func chargeFeeScript(db map[string]*Row, id string, cents int64) error {
	db[id].Cents -= cents
	return nil
}
