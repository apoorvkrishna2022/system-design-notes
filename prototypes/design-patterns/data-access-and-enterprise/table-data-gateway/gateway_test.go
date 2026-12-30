package main

import (
	"errors"
	"testing"
)

func TestGateways(t *testing.T) {
	tab := seed()
	g := FlagGateway{tab}
	if n := g.DisableAll(); n != 100 || tab.Queries != 1 {
		t.Fatal(n, tab.Queries)
	}
	all := g.FindAll()
	all[0].Percent = 1 // a returned record is a copy
	row, err := FindFlag(tab, "flag-00")
	if err != nil || row.Percent != 100 || row.Enabled {
		t.Fatal(row, err)
	}
	if _, err := FindFlag(tab, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
