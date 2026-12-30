// Todo-list driven agent: an ordinary tool loop, plus a list the model keeps
// and a harness that refuses to finish while items are open.
package main

import (
	"context"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const maxNudges = 2

var ErrUnfinished = errors.New("model stopped with open todo items")

type Agent struct {
	Model kit.Model
	Tools *kit.Registry // work tools; todo_write is added by Run
	List  *List
}

func (a *Agent) Run(ctx context.Context, task string, turns int) (string, error) {
	tools := a.Tools.Subset(names(a.Tools)...)
	if err := tools.Register(a.List.Tool()); err != nil {
		return "", err
	}
	history := []kit.Message{kit.User(task)}
	nudges := 0
	for range turns {
		resp, err := a.Model.Complete(ctx, kit.Request{
			System:   "First write a todo list with todo_write. Keep one item in_progress, do it, mark it done. Finish only when all are done.",
			Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason == kit.StopToolUse {
			results := tools.ExecuteAll(ctx, resp.Message.ToolCalls)
			for i, c := range resp.Message.ToolCalls {
				if c.Name != "todo_write" && !results[i].IsError {
					a.List.Worked++
				}
			}
			history = append(history, kit.Results(results...))
			continue
		}
		// The model says it is finished. Check the list, not the claim.
		if len(a.List.Repo.Load()) > 0 && a.List.Open() == 0 {
			return resp.Message.Text, nil
		}
		if nudges == maxNudges {
			break
		}
		nudges++
		history = append(history, kit.User(fmt.Sprintf("Not finished: %d open. List: %s", a.List.Open(), a.List.Render())))
	}
	return "", fmt.Errorf("%w: %s", ErrUnfinished, a.List.Render())
}

func names(r *kit.Registry) (out []string) {
	for _, d := range r.Defs() {
		out = append(out, d.Name)
	}
	return out
}
