package demo

import (
	"context"
	"io"
	"testing"

	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func TestDemoRuns(t *testing.T) {
	if err := Run(context.Background(), io.Discard, cli.Offline); err != nil {
		t.Fatal(err)
	}
}
