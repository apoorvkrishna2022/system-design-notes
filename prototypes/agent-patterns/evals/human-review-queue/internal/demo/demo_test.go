package demo

import (
	"context"
	"flag"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestStory(t *testing.T) {
	var out strings.Builder
	if err := Run(context.Background(), &out, kit.AddFlags(flag.NewFlagSet("t", flag.ContinueOnError))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "stale lease") {
		t.Error("late submit not shown")
	}
}
