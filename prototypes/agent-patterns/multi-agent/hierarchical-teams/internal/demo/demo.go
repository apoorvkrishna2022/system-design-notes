// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/domain"
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/repository"
	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

func script() *kit.Fake {
	plan := func(to, task, to2, task2 string) kit.Step {
		return kit.Say(fmt.Sprintf(`{"assignments":[{"to":%q,"task":%q},{"to":%q,"task":%q}]}`, to, task, to2, task2))
	}
	return kit.NewFake().
		On("director", plan("research-lead", "Survey demand and rivals", "writing-lead", "Draft the announcement"), agent.Bullets("Director summary. ")).
		On("research-lead", plan("demand", "Estimate demand drivers", "rivals", "List rival offers"), agent.Bullets("Research team. ")).
		On("demand", kit.Say("Commuters and students are the main groups.")).
		On("rivals", kit.Say("One rival offers a monthly pass.")).
		On("writing-lead", plan("drafter", "Write two sentences", "editor", "Tighten the draft")).
		On("drafter", kit.Say("Ride the new bike share. Docks open near stations.")).
		On("editor", kit.Say("Bike share opens: docks by every station."))
}

// Run executes the scenario. The writing team's budget is one call short of
// what it needs, to show a failure being reported upwards.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
	chart, err := repository.NewOrgChart("director",
		domain.Node{Name: "director", System: "You direct two teams.", Reports: []string{"research-lead", "writing-lead"}},
		domain.Node{Name: "research-lead", System: "You lead research.", Reports: []string{"demand", "rivals"}},
		domain.Node{Name: "writing-lead", System: "You lead writing.", Reports: []string{"drafter", "editor"}, Calls: 3},
		domain.Node{Name: "demand", System: "You study demand."},
		domain.Node{Name: "rivals", System: "You study competitors."},
		domain.Node{Name: "drafter", System: "You draft copy."},
		domain.Node{Name: "editor", System: "You edit copy."},
	)
	if err != nil {
		return err
	}
	reports := repository.NewReports()
	org := service.Org{Model: kit.Traced(kit.Limit(live, budget), trace), Chart: chart, Reports: reports}
	trace.Section("plans go down, reports come up; writing team is capped at 3 calls")
	final := org.Run(ctx, "director", "Prepare the launch of a city bike share.")
	trace.Section("reports in the order they were filed")
	for _, r := range reports.All() {
		trace.Log(r.From, "report", "%s", r.Text)
	}
	fmt.Fprintf(w, "\ndirector (failed=%v): %s\nspend: %s\n", final.Failed, final.Text, budget)
	return nil
}
