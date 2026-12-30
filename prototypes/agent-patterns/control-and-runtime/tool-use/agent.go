package main

import (
	"context"
	"errors"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// ErrStuck means the model asked for the same call again and again. A call
// budget would also stop it, but later and with a less useful message.
var ErrStuck = errors.New("model repeats the same tool call")

const maxRepeats = 3

// runAgent is the whole tool-use pattern:
//
//	ask the model -> it names a tool and arguments -> OUR code decides whether
//	to run it -> the result goes back into the history -> ask again.
//
// The model never executes anything. The loop ends when the model answers in
// text, when it is stuck, or when the budget behind the model runs out.
func runAgent(ctx context.Context, model kit.Model, reg *kit.Registry, question string) (string, error) {
	history := []kit.Message{kit.User(question)}
	seen := map[string]int{}
	for {
		resp, err := model.Complete(ctx, kit.Request{
			System:   "You are a shop assistant. Use the tools; never guess prices or stock.",
			Messages: history,
			Tools:    reg.Defs(),
		})
		if err != nil {
			return "", err
		}
		if err := resp.Err(); err != nil {
			return "", err // a cut-off or refused reply may hold half a tool call
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, nil
		}
		for _, c := range resp.Message.ToolCalls {
			key := c.Name + " " + string(c.Args)
			if seen[key]++; seen[key] >= maxRepeats {
				return "", ErrStuck
			}
		}
		// Every call needs exactly one result, in one user turn. Failures are
		// results too (IsError), so the model can read them and correct itself.
		history = append(history, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
}
