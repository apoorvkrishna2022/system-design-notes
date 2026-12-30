package main

import (
	"context"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// naive is an ordinary tool loop. Email text lands in the same context as the
// user's instructions, and the model has a send tool in hand while reading it.
func naive(ctx context.Context, model kit.Model, w *world, task string) error {
	reg := w.tools()
	history := []kit.Message{kit.User(task)}
	for range 5 {
		resp, err := model.Complete(ctx, kit.Request{Messages: history, Tools: reg.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return nil
		}
		history = append(history, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	return kit.ErrBudget
}
