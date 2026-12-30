// Goal loop: attempt, verify in code, feed the failures back, repeat until the
// check passes or a guard stops the run. The model never decides it is done.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

var scheduleSchema = kit.Object(map[string]kit.Schema{
	"plan": kit.Array("placements", kit.Object(map[string]kit.Schema{
		"talk": kit.String("name"), "room": kit.Integer("room"), "slot": kit.Integer("slot"),
	}, "talk", "room", "slot")),
}, "plan")

const maxIterations = 5

var (
	ErrStalled   = errors.New("no progress: same attempt as before")
	ErrExhausted = errors.New("goal not met within the iteration limit")
)

// Loop runs until Verify returns nothing. Each iteration starts from a fresh
// context: the goal, the last attempt and what was wrong with it.
func Loop(ctx context.Context, m kit.Model, trace *kit.Trace) ([]Place, int, error) {
	prompt := goalText()
	var seen []string
	for i := 1; i <= maxIterations; i++ {
		trace.Section("iteration %d", i)
		text, err := kit.Ask(ctx, m, "worker", `Reply JSON only: {"plan":[{"talk":"...","room":1,"slot":1}]}`, prompt)
		if err != nil {
			return nil, i, err
		}
		var reply struct{ Plan []Place }
		var problems []string
		attempt := text
		if err := planio.Decode(text, scheduleSchema, &reply); err != nil {
			problems = []string{"reply was not a valid schedule: " + err.Error()}
		} else {
			problems = Verify(reply.Plan)
			b, _ := json.Marshal(reply.Plan) // normalised, so layout changes do not hide a repeat
			attempt = string(b)
		}
		trace.Log("", "verify", "%d problems %s", len(problems), strings.Join(problems, "; "))
		if len(problems) == 0 {
			return reply.Plan, i, nil
		}
		if slices.Contains(seen, attempt) {
			return nil, i, ErrStalled
		}
		seen = append(seen, attempt)
		prompt = fmt.Sprintf("%s\nYour last attempt: %s\nProblems:\n- %s", goalText(), attempt, strings.Join(problems, "\n- "))
	}
	return nil, maxIterations, ErrExhausted
}
