// Command episodic-memory learns from a failed attempt and does better next time.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// The worker flashes first, unless its prompt carries a lesson about charging
// or it has just seen the battery error.
func worker(req kit.Request) (*kit.Response, error) {
	do := func(name string) (*kit.Response, error) { return kit.CallTools(kit.NewCall(name, "{}"))(req) }
	last := script.Last(req)
	if len(last.ToolResults) == 0 {
		if strings.Contains(req.System, "Charge the robot") {
			return do("charge")
		}
		return do("flash_firmware")
	}
	switch r := last.ToolResults[0]; {
	case r.IsError:
		return do("charge")
	case strings.HasPrefix(r.Content, "battery"):
		return do("flash_firmware")
	}
	return kit.Say("Done.")(req)
}

func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"worker": worker,
		"reflector": script.Rule(func(p string) string {
			if strings.Contains(p, "battery") {
				return "Charge the robot to at least 50% before flashing firmware."
			}
			return ""
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
