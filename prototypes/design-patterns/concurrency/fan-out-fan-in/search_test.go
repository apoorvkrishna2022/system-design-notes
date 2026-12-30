package main

import (
	"context"
	"testing"
	"time"
)

func TestSearchSortsAndSkipsSlow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	offers, missed := Search(ctx, []Supplier{
		{"b", 200, time.Millisecond}, {"a", 100, 5 * time.Millisecond}, {"slow", 1, time.Minute},
	})
	if missed != 1 || len(offers) != 2 || offers[0].Supplier != "a" {
		t.Fatalf("offers=%v missed=%d", offers, missed)
	}
}
