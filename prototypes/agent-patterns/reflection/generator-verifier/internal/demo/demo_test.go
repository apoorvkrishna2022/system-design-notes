package demo

import (
	"context"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestDemoRunsOffline(t *testing.T) {
	var out strings.Builder
	if err := Run(context.Background(), &out, &kit.Options{}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`accepted: n*(n+1)/2`, `no candidate passed`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
