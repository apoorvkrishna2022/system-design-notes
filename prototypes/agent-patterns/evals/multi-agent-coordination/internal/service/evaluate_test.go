package service_test

import (
	"context"
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/demo"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/domain"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/repository"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/service"
)

func TestScenarios(t *testing.T) {
	want := map[string]struct {
		outcome bool
		modes   []string
	}{
		"clean":     {true, nil},
		"lucky":     {true, []string{"FM-1.3", "ungrounded", "FM-3.2"}},
		"withheld":  {false, []string{"FM-2.4", "FM-3.3"}},
		"ping-pong": {false, []string{"FM-1.3", "FM-1.5"}},
	}
	runs := repository.NewRuns()
	for _, sc := range demo.Scenarios {
		team := service.Team{Model: demo.Script(sc), Runs: runs}
		if err := team.Run(context.Background(), sc.Name, demo.Task); err != nil {
			t.Fatal(err)
		}
		s := service.Evaluate(demo.Task, runs.Get(sc.Name))
		var modes []string
		for _, f := range s.Failures {
			modes = append(modes, f.Mode)
		}
		all := strings.Join(modes, ";")
		w := want[sc.Name]
		if s.Outcome != w.outcome || (w.modes == nil && len(modes) > 0) {
			t.Errorf("%s: outcome %v modes %v", sc.Name, s.Outcome, modes)
		}
		for _, m := range w.modes {
			if !strings.Contains(all, m) {
				t.Errorf("%s: missing %s in %v", sc.Name, m, modes)
			}
		}
		if n := len(runs.Get(sc.Name).Events); n > service.MaxTurns {
			t.Errorf("%s: %d events", sc.Name, n)
		}
	}
}

func TestParseCommandRejectsJunk(t *testing.T) {
	for _, bad := range []string{"", "rm -rf /", "send nobody hi", "send writer", "verify maybe", "done"} {
		if e := service.ParseCommand(service.Writer, bad); e.Kind != domain.Invalid {
			t.Errorf("%q parsed as %s", bad, e.Kind)
		}
	}
}
