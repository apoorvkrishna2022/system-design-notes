// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/domain"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/repository"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/service"
)

func script() *kit.Fake {
	return kit.NewFake().
		On("researcher", kit.Say("40 docks planned. Monthly pass costs 199 rupees.")).
		On("writer",
			kit.Say("Join 10000 happy riders! 40 docks, pass 199 rupees."), // failure: invented figure
			kit.Say("40 docks across town. Ride all month for 199 rupees.")).
		On("editor", kit.Say("Ride all month for 199 rupees. 40 docks across town."))
}

// Run executes the crew.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
	crew := service.Crew{
		Model: kit.Traced(kit.Limit(live, budget), trace), Outputs: repository.NewMemory(),
		Checks: map[string]service.Check{"copy": service.NoNewNumbers, "final": service.NoNewNumbers},
		Roles: map[string]domain.Role{
			"researcher": {Name: "researcher", Title: "market researcher", Goal: "collect facts", Backstory: "careful with sources"},
			"writer":     {Name: "writer", Title: "copywriter", Goal: "write exciting copy", Backstory: "loves a big headline"},
			"editor":     {Name: "editor", Title: "editor", Goal: "make it clear and true", Backstory: "former fact checker"},
		},
	}
	trace.Section("three roles, three tasks, context flows forward")
	out, err := crew.Kickoff(ctx, []domain.Task{
		{ID: "notes", Role: "researcher", Description: "List facts about the bike share launch."},
		{ID: "copy", Role: "writer", Description: "Write a two sentence advert.", Needs: []string{"notes"}},
		{ID: "final", Role: "editor", Description: "Edit the advert.", Needs: []string{"notes", "copy"}},
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nfinal: %s\nspend: %s\n", out, budget)
	return nil
}
