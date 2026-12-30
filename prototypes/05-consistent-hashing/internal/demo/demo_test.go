package demo

import (
	"strings"
	"testing"
)

func TestRuns(t *testing.T) {
	var b strings.Builder
	Run(&b)
	if !strings.Contains(b.String(), "== 6.") {
		t.Fatal("demo incomplete")
	}
}
