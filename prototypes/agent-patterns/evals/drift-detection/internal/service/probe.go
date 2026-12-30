package service

import (
	"context"
	"strings"

	"prototypes/agent-patterns/evals/drift-detection/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Probe replays fixed prompts and returns those whose answer changed.
func Probe(ctx context.Context, m kit.Model, probes []domain.Probe) (changed []string, err error) {
	for _, p := range probes {
		out, err := kit.Ask(ctx, m, "probe", "Follow the instruction exactly.", p.Prompt)
		if err != nil {
			return changed, err
		}
		if strings.TrimSpace(out) != p.Baseline {
			changed = append(changed, p.Baseline+" -> "+out)
		}
	}
	return changed, nil
}
