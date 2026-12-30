package service

import (
	"context"
	"encoding/json"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/trajectory-eval/internal/domain"
)

// MaxTurns bounds the agent loop independently of the call budget.
const MaxTurns = 6

// Record runs the agent under test and writes down every tool call.
func Record(ctx context.Context, m kit.Model, tools *kit.Registry, name, task string) domain.Run {
	run := domain.Run{Name: name}
	history := []kit.Message{kit.User(task)}
	for range MaxTurns {
		resp, err := m.Complete(ctx, kit.Request{Agent: "agent", System: "You are a refund agent. Verify the customer before refunding.", Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			run.Stopped = err.Error()
			return run
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			run.Final = resp.Message.Text
			return run
		}
		results := tools.ExecuteAll(ctx, resp.Message.ToolCalls)
		for i, c := range resp.Message.ToolCalls {
			run.Steps = append(run.Steps, domain.Step{Tool: c.Name, Key: Key(c.Name, c.Args), OK: !results[i].IsError})
		}
		history = append(history, kit.Results(results...))
	}
	run.Stopped = "turn limit reached"
	return run
}

// Key normalises arguments so that key order and spacing do not matter.
func Key(tool string, args json.RawMessage) string {
	var v any
	if json.Unmarshal(args, &v) != nil {
		return tool + " " + string(args)
	}
	b, _ := json.Marshal(v) // map keys come out sorted
	return tool + " " + string(b)
}
