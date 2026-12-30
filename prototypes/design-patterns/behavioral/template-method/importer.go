package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
)

type Txn struct {
	Ref   string `json:"ref"`
	Cents int    `json:"cents"`
}

// Format is the set of steps that differ between banks.
type Format interface {
	Name() string
	Parse(raw string) ([]Txn, error)
}

// Ledger is where imports end up; Seen makes re-uploads harmless.
type Ledger struct {
	Total int
	Seen  map[string]bool
}

type Report struct{ Imported, Duplicates, Invalid int }

// Import is the template method: the order of steps and the rules every bank
// must obey are fixed here. Go has no inheritance, so the "abstract methods"
// are an interface passed in.
func Import(l *Ledger, f Format, raw string) (Report, error) {
	var r Report
	txns, err := f.Parse(raw) // varying step
	if err != nil {
		return r, fmt.Errorf("%s: %w", f.Name(), err) // nothing was written
	}
	if l.Seen == nil {
		l.Seen = map[string]bool{}
	}
	for _, t := range txns {
		switch {
		case t.Ref == "" || t.Cents <= 0:
			r.Invalid++
		case l.Seen[t.Ref]:
			r.Duplicates++
		default:
			l.Seen[t.Ref] = true
			l.Total += t.Cents
			r.Imported++
		}
	}
	return r, nil
}

// CSVBank parses "ref,cents" lines.
type CSVBank struct{}

func (CSVBank) Name() string { return "csv-bank" }
func (CSVBank) Parse(raw string) ([]Txn, error) {
	rows, err := csv.NewReader(strings.NewReader(raw)).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Txn
	for _, row := range rows {
		var t Txn
		if len(row) != 2 {
			return nil, fmt.Errorf("want 2 columns, got %d", len(row))
		}
		t.Ref = row[0]
		if _, err := fmt.Sscan(row[1], &t.Cents); err != nil {
			return nil, fmt.Errorf("amount %q: %w", row[1], err)
		}
		out = append(out, t)
	}
	return out, nil
}

// JSONBank parses an array of objects.
type JSONBank struct{}

func (JSONBank) Name() string { return "json-bank" }
func (JSONBank) Parse(raw string) (out []Txn, err error) {
	err = json.Unmarshal([]byte(raw), &out)
	return out, err
}
