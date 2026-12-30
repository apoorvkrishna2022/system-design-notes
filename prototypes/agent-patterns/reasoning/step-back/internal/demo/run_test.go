package demo

import (
	"context"
	"io"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestDemoRunsToTheEnd(t *testing.T) {
	if err := Run(context.Background(), io.Discard, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
}
