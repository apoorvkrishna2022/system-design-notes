package service

import (
	"context"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/domain"
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

func TestCycleRejected(t *testing.T) {
	_, err := repository.NewOrgChart("a", domain.Node{Name: "a", Reports: []string{"b"}}, domain.Node{Name: "b", Reports: []string{"a"}})
	if err == nil {
		t.Fatal("cycle accepted")
	}
}

func TestTeamBudgetAndSkipLevel(t *testing.T) {
	chart, err := repository.NewOrgChart("boss",
		domain.Node{Name: "boss", Reports: []string{"lead"}},
		domain.Node{Name: "lead", Reports: []string{"w"}, Calls: 1},
		domain.Node{Name: "w"})
	if err != nil {
		t.Fatal(err)
	}
	fake := kit.NewFake().On("boss", kit.Say(`{"assignments":[{"to":"lead","task":"x"}]}`), agent.Quote("")).
		On("lead", kit.Say(`{"assignments":[{"to":"w","task":"y"}]}`))
	reps := repository.NewReports()
	Org{fake, chart, reps}.Run(context.Background(), "boss", "t")
	all := reps.All()
	if len(all) != 3 || !all[0].Failed || !all[1].Failed || all[2].Failed {
		t.Fatalf("worker and lead should fail on the team budget, boss should report it: %+v", all)
	}
}
