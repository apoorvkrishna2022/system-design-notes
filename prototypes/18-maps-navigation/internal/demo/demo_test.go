package demo

import (
	"io"
	"testing"
)

func TestRun(t *testing.T) {
	if err := Run(io.Discard); err != nil {
		t.Fatal(err)
	}
}
