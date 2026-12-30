package demo

import (
	"io"
	"testing"
)

func TestDemoRuns(t *testing.T) {
	if err := Run(io.Discard); err != nil {
		t.Fatal(err)
	}
}
