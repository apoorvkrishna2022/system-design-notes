package main

import (
	"errors"
	"testing"
)

func TestTranslation(t *testing.T) {
	a := LegacyAdapter{crm()}
	c, err := a.Find("000002")
	if err != nil || c.FirstName != "RAVI" || c.Active || c.BalancePaise != -500 || c.Born.Year() != 1985 {
		t.Fatal(c, err)
	}
	if _, err := a.Find("000003"); err == nil {
		t.Fatal("corrupt record accepted")
	}
	if _, err := a.Find("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	a.CRM["x"] = "short"
	if _, err := a.Find("x"); err == nil {
		t.Fatal("short record accepted")
	}
}
