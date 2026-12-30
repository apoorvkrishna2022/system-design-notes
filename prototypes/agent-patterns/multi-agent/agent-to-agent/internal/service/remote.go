// Package service is the remote agent: it turns messages into task progress.
// The caller sees states and artifacts, never the agent's prompt or tools.
package service

import (
	"context"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/repository"
	"prototypes/agent-patterns/multi-agent/internal/agent"
)

const maxText, maxHistory = 2000, 10

// Remote runs tasks with one agent.
type Remote struct {
	Model kit.Model
	Agent agent.Agent
	Tasks repository.Tasks
}

// Send starts a task, or continues one that is waiting for input.
func (r Remote) Send(ctx context.Context, msg domain.Message) (domain.Task, error) {
	if msg.Role != "ROLE_USER" || msg.MessageID == "" || msg.Text() == "" || len(msg.Text()) > maxText {
		return domain.Task{}, fmt.Errorf("%w: need messageId, ROLE_USER and 1-%d bytes of text", domain.ErrInvalid, maxText)
	}
	id := msg.TaskID
	if id == "" {
		id = r.Tasks.Create().ID
	}
	t, err := r.Tasks.Update(id, func(t *domain.Task) error {
		if len(t.History) >= maxHistory {
			return domain.ErrUnsupported
		}
		msg.TaskID = id
		t.History = append(t.History, msg)
		return t.Move(domain.Working)
	})
	if err != nil {
		return t, err
	}
	var b strings.Builder
	for _, m := range t.History {
		fmt.Fprintf(&b, "%s: %q\n", m.Role, m.Text())
	}
	out, runErr := agent.Run(ctx, r.Model, r.Agent, b.String())
	return r.Tasks.Update(id, func(t *domain.Task) error {
		if t.Status.State == domain.Canceled {
			return nil // canceled while we were working: drop the result
		}
		reply := func(text string) *domain.Message {
			m := domain.Message{MessageID: fmt.Sprintf("%s-reply-%d", id, len(t.History)), TaskID: id, Role: "ROLE_AGENT", Parts: []domain.Part{{Text: text}}}
			t.History = append(t.History, m)
			return &m
		}
		question, asks := strings.CutPrefix(out, "NEED:")
		switch {
		case runErr != nil:
			// Internal errors are not the caller's business.
			err := t.Move(domain.Failed)
			t.Status.Message = reply("the agent could not finish the task")
			return err
		case asks:
			err := t.Move(domain.InputRequired)
			t.Status.Message = reply(strings.TrimSpace(question))
			return err
		}
		t.Artifacts = append(t.Artifacts, domain.Artifact{ArtifactID: id + "-result", Parts: []domain.Part{{Text: out}}})
		return t.Move(domain.Completed)
	})
}

// Get returns a task.
func (r Remote) Get(id string) (domain.Task, error) { return r.Tasks.Get(id) }

// Cancel stops a task that has not finished.
func (r Remote) Cancel(id string) (domain.Task, error) {
	return r.Tasks.Update(id, func(t *domain.Task) error {
		if t.Status.State.Terminal() {
			return domain.ErrNotCancelable
		}
		return t.Move(domain.Canceled)
	})
}
