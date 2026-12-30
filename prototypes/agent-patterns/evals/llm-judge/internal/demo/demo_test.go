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
	if NaiveScore(Cases[1].Answer) <= NaiveScore(Cases[0].Answer) {
		t.Error("naive eval should be fooled by the polished wrong answer")
	}
	for _, want := range []string{"SCRIPTED", "polished-wrong  0.67     true      fail", "short-right     1.00     true      pass"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}
