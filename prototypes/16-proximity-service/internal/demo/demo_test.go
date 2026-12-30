package demo

import (
	"io"
	"testing"
)

func TestRun(t *testing.T) { Run(io.Discard, 3000) }
