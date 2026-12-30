package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBudgetTravels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dbWork.Store(0)
		if err := orders("100", true); !errors.Is(err, ErrNoBudget) {
			t.Fatalf("want ErrNoBudget, got %v", err)
		}
		if dbWork.Load() != 0 {
			t.Fatal("database should not have been touched")
		}
		if err := orders("1000", true); err != nil || dbWork.Load() != 200 {
			t.Fatalf("err=%v work=%d", err, dbWork.Load())
		}
		ctx, cancel := Decode(t.Context(), "500")
		defer cancel()
		time.Sleep(100 * time.Millisecond)
		if got := Encode(ctx); got != "400" {
			t.Fatalf("remaining budget = %s, want 400", got)
		}
	})
}
