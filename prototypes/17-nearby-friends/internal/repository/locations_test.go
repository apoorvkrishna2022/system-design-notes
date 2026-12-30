package repository

import (
	"testing"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/domain"
)

func TestTTL(t *testing.T) {
	clk := &clock.Clock{}
	c := NewTTLLocations(clk.Now, time.Minute)
	c.Set("a", domain.Loc{})
	c.Set("b", domain.Loc{})
	clk.Advance(40 * time.Second)
	c.Set("a", domain.Loc{}) // refresh
	clk.Advance(40 * time.Second)
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have expired")
	}
	if _, ok := c.Get("a"); !ok || c.Len() != 1 {
		t.Fatal("a should be alive")
	}
}
