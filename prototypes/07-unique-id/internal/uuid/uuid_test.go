package uuid

import (
	"bytes"
	"regexp"
	"testing"

	"prototypes/07-unique-id/internal/clock"
)

func TestFormatAndOrder(t *testing.T) {
	format := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-([47])[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if m := format.FindStringSubmatch(NewV4().String()); m == nil || m[1] != "4" {
		t.Fatal("bad v4")
	}
	g := NewV7(clock.NewSim(1_700_000_000_000)) // frozen: exercises the counter
	var prev UUID
	for range 10_000 {
		u := g.Next()
		if bytes.Compare(u[:], prev[:]) <= 0 || format.FindStringSubmatch(u.String())[1] != "7" {
			t.Fatal("v7 not ordered", u)
		}
		prev = u
	}
}
