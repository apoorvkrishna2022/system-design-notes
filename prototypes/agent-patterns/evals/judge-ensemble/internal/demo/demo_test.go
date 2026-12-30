package demo

import (
	"context"
	"flag"
	"strings"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/service"
)

func TestDiversePanelBeatsEveryMemberClonesDoNot(t *testing.T) {
	items := dataset(200)
	v, err := collect(context.Background(), service.New(scriptedJudges(), diverse), items)
	if err != nil {
		t.Fatal(err)
	}
	var panel service.Stats
	single := make([]service.Stats, 3)
	for i, it := range items {
		panel.Add(service.Majority(v[i]), it.Defect)
		for m := range single {
			single[m].Add(service.Majority(v[i][m:m+1]), it.Defect)
		}
	}
	for m, s := range single {
		if panel.Accuracy() <= s.Accuracy() {
			t.Errorf("member %d is not beaten: %v vs %v", m, s.Accuracy(), panel.Accuracy())
		}
	}
	v, err = collect(context.Background(), service.New(scriptedJudges(), clones), items)
	if err != nil {
		t.Fatal(err)
	}
	for _, votes := range v {
		if votes[0] != votes[1] || votes[1] != votes[2] {
			t.Fatal("clones must agree")
		}
	}
}

func TestWholeDemoFitsItsBudget(t *testing.T) {
	var out strings.Builder
	if err := Run(context.Background(), &out, kit.AddFlags(flag.NewFlagSet("t", flag.ContinueOnError))); err != nil {
		t.Fatal(err)
	}
}
