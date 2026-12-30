package demo

import (
	"io"
	"testing"
)

func TestDemoRuns(t *testing.T) {
	if err := Run(io.Discard, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
