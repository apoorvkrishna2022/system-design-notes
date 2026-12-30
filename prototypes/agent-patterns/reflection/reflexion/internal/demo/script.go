package demo

import (
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// scriptedActor is a stand-in policy, NOT intelligence: it starts with a naive
// plan and applies a fix only when a matching lesson is in its prompt. That
// makes the effect of memory visible and deterministic.
func scriptedActor(req kit.Request) (*kit.Response, error) {
	prompt := req.Messages[len(req.Messages)-1].Text
	plan := []string{"charge_card", "print_label", "ship"}
	if strings.Contains(prompt, "reserve_stock first") {
		plan = append([]string{"reserve_stock"}, plan...)
	}
	if strings.Contains(prompt, "validate_address before") {
		plan = append([]string{"validate_address"}, plan...)
	}
	return kit.Say(fmt.Sprintf(`{"plan":["%s"]}`, strings.Join(plan, `","`)))(req)
}

// scriptedReflector turns the environment's error into a lesson.
func scriptedReflector(req kit.Request) (*kit.Response, error) {
	prompt := req.Messages[len(req.Messages)-1].Text
	switch {
	case strings.Contains(prompt, "reserve_stock has not happened"):
		return kit.Say("Do reserve_stock first, before charging.")(req)
	case strings.Contains(prompt, "validate_address has not happened"):
		return kit.Say("Run validate_address before print_label.")(req)
	}
	return kit.Say("Be more careful.")(req)
}
