package demo

import (
	"io"
	"testing"
)

func TestRun(t *testing.T) {
	if err := Run(io.Discard, 20000); err != nil {
		t.Fatal(err)
	}
}
