// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/prompt-chaining/internal/service"
)

const changes = "Added dark mode. Removed the v1 /export endpoint. Fixed a login crash."

const (
	badOutline  = "- Dark mode\n- Login crash fixed"
	goodOutline = "- Dark mode\n- Login crash fixed\n- Breaking: v1 /export removed"
	draft       = "This release adds dark mode and fixes a login crash. Breaking change: the v1 /export endpoint is removed."
	sms         = "New: dark mode, login fix. Breaking: v1 /export removed."
)

// Run plays both scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	scenarios := []struct {
		title string
		fake  *kit.Fake
	}{
		{"A gate catches a missing section, the retry fixes it", kit.NewFake(
			kit.Say(badOutline), kit.Say(goodOutline), kit.Say(draft), kit.Say(sms))},
		{"Failure: a step never passes, so the chain stops and later steps cost nothing", kit.NewFake(
			kit.Say(goodOutline),
			kit.Say(strings.Repeat("Very exciting news! ", 30)),
			kit.Say(strings.Repeat("Truly exciting news! ", 30)))},
	}
	tr := kit.NewTrace(w)
	for _, s := range scenarios {
		model, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		tr.Section("%s", s.title)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
		chain := service.Chain{
			Model: kit.Traced(kit.Limit(model, budget), tr),
			Trace: tr,
			Steps: service.ReleaseNotes(),
		}
		done, err := chain.Run(ctx, changes)
		if err != nil {
			tr.Log("", "stopped", "%v", err)
		}
		tr.Log("", "summary", "%d of %d steps completed; %s", len(done), len(chain.Steps), budget)
	}
	return nil
}
