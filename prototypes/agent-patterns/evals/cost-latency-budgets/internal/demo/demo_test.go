package demo

import (
	"context"
	"strings"
	"testing"
)

// The whole offline run must finish without exhausting a script or a budget,
// and print the same output every time.
func TestDemoIsDeterministic(t *testing.T) {
	run := func() string {
		var out strings.Builder
		c := &VirtualClock{}
		err := Run(context.Background(), &out, Script(c), c.Now)
		if err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if a, b := run(), run(); a != b {
		t.Fatal("output differs between runs")
	}
}
