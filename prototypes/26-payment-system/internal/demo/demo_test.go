package demo

import (
	"strings"
	"testing"
)

func TestDemoRuns(t *testing.T) {
	var out strings.Builder
	if err := Run(&out, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "balances identical: true") {
		t.Fatal("unexpected output")
	}
}
