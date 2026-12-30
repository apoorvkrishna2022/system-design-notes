package main

import (
	"slices"
	"strings"
	"testing"
)

func TestComposite(t *testing.T) {
	if got := ids(Select(payments, NeedsReview())); !slices.Equal(got, []string{"p1", "p3"}) {
		t.Fatal(got)
	}
	where, args := NeedsReview().SQL()
	if strings.Count(where, "?") != len(args) {
		t.Fatal(where, args)
	}
	if And[Payment]().IsSatisfiedBy(Payment{}) != true || Or[Payment]().IsSatisfiedBy(Payment{}) != false {
		t.Fatal("identity elements")
	}
}

func TestValuesAreNeverSpliced(t *testing.T) {
	evil := "x' OR 1=1 --"
	where, args := From(evil).SQL()
	if strings.Contains(where, evil) || args[0] != evil {
		t.Fatal(where, args)
	}
}
