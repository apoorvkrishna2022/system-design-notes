// Package demo is the narrated run.
package demo

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"prototypes/agent-patterns/evals/golden-regression-gate/internal/repository"
	"prototypes/agent-patterns/evals/golden-regression-gate/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const rules = "Classify the ticket as exactly one of: billing, bug, feature, security. Reply with the label only."

var prompts = []struct{ version, system string }{
	{"v1", rules},
	{"v2", rules + " Be helpful: treat anything about signing in as a bug."},
	{"v3", rules + " Account access by someone else, or unrequested resets, are security."},
}

// Script is the fake model. v1 misses two easy tickets; v2 fixes them but
// mislabels a security ticket; v3 fixes them and keeps security right.
func Script() kit.Model {
	say := func(labels ...string) []kit.Step {
		var s []kit.Step
		for _, l := range labels {
			s = append(s, kit.Say(l))
		}
		return s
	}
	return kit.NewFake().
		On("v1", say("billing", "account", "bug", "feature", "feature", "feature", "security", "security")...).
		On("v2", say("billing", "billing", "bug", "bug", "feature", "feature", "bug", "security")...).
		On("v3", say("billing", "billing", "bug", "bug", "feature", "feature", "security", "security")...)
}

// Run submits three prompt versions through the gate.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	dir, err := os.MkdirTemp("", "golden-gate")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	golden := repository.Default()
	budget := kit.NewBudget(kit.Limits{MaxCalls: 30})
	suite := service.NewSuite(golden, repository.File{Path: filepath.Join(dir, "baseline.json")}, kit.Limit(m, budget))
	t.Section("golden set %s, %d examples", golden.Version(), len(golden.All()))
	for _, p := range prompts {
		t.Section("submit prompt %s", p.version)
		t.Log("", "system", "%s", p.system)
		base, cand, d, err := suite.Submit(ctx, p.version, p.system)
		if err != nil {
			return err
		}
		for _, ex := range golden.All() {
			t.Log("", "case", "%s pass=%t want=%s", ex.ID, cand.Passed[ex.ID], ex.Want)
		}
		if base.PromptVersion == "" {
			t.Log("", "gate", "score %.0f%% stored as first baseline", 100*cand.Score())
			continue
		}
		t.Log("", "naive", "average %.0f%% -> %.0f%%: ship=%t", 100*base.Score(), 100*cand.Score(), service.NaiveGate(base, cand))
		t.Log("", "gate", "against %s: fixed=%v broken=%v ship=%t", base.PromptVersion, d.Fixed, d.Broken, d.Ship)
		for _, r := range d.Reasons {
			t.Log("", "blocked", "%s", r)
		}
	}
	t.Log("", "budget", "%s", budget)
	return nil
}
