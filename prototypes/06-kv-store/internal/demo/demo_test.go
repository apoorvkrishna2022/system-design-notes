package demo

import (
	"strings"
	"testing"
)

func TestRuns(t *testing.T) {
	var out strings.Builder
	if err := Run(&out); err != nil || !strings.Contains(out.String(), "== 7.") {
		t.Fatal(err, out.String())
	}
}
