package main

import (
	"strings"
	"testing"
)

func TestVisitors(t *testing.T) {
	total, tax, p := &Total{}, &Tax{}, &Printer{}
	invoice().Accept(total)
	invoice().Accept(tax)
	invoice().Accept(p)
	if total.Cents != 5100 || tax.Cents != 80+100+40+580 {
		t.Fatal(total.Cents, tax.Cents)
	}
	if !strings.Contains(p.Out.String(), "\n    storage 500GB") {
		t.Fatal("nesting lost:\n" + p.Out.String())
	}
}
