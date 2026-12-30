// Package service delivers messages between equals. Nobody is in charge, so
// termination has to be designed in.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/network/internal/domain"
	"prototypes/agent-patterns/multi-agent/network/internal/repository"
)

var (
	// ErrQuiet means no messages are left and nobody gave an answer.
	ErrQuiet = errors.New("network went quiet without an answer")
	// ErrTooManyMessages means the delivery limit was hit.
	ErrTooManyMessages = errors.New("delivery limit reached")
)

// Network connects every peer to every other peer.
type Network struct {
	Model         kit.Model
	Peers         map[string]string // name -> system prompt
	Mail          repository.Mailbox
	Memory        repository.Memory
	Trace         *kit.Trace
	MaxDeliveries int // default 12
	MaxHops       int // default 6
}

// Run sends the task to one peer and delivers until someone calls done.
func (n Network) Run(ctx context.Context, first, task string) (string, error) {
	limit, maxHops := n.MaxDeliveries, n.MaxHops
	if limit <= 0 {
		limit = 12
	}
	if maxHops <= 0 {
		maxHops = 6
	}
	n.Mail.Send(domain.Message{From: "user", To: first, Text: task})
	for range limit {
		msg, ok := n.Mail.Next()
		if !ok {
			return "", ErrQuiet
		}
		var answer string
		a := agent.Agent{Name: msg.To, Tools: kit.NewRegistry(n.send(msg, maxHops), done(&answer)),
			System: n.Peers[msg.To] + " Peers you can message: " + strings.Join(slices.Sorted(maps.Keys(n.Peers)), ", ") +
				". Call done when the user's task is solved."}
		n.Memory.Add(msg.To, msg.From+" said: "+msg.Text)
		if _, err := agent.Run(ctx, n.Model, a, strings.Join(n.Memory.Recall(msg.To), "\n")); err != nil {
			return "", err
		}
		if answer != "" {
			return answer, nil
		}
	}
	return "", ErrTooManyMessages
}

func (n Network) send(in domain.Message, maxHops int) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "send", Description: "Message another peer.",
			Schema: kit.Object(map[string]kit.Schema{"to": kit.String("peer name"), "text": kit.String("message")}, "to", "text")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var a struct{ To, Text string }
			if err := json.Unmarshal(raw, &a); err != nil {
				return "", err
			}
			if _, ok := n.Peers[a.To]; !ok || a.To == in.To {
				return "", fmt.Errorf("no other peer named %q", a.To)
			}
			if len(a.Text) > 2000 {
				return "", errors.New("message too long")
			}
			if in.Hops+1 > maxHops {
				n.Trace.Log(in.To, "dropped", "hop limit")
				return "", errors.New("this thread is too long: answer or stop")
			}
			if !n.Mail.Send(domain.Message{From: in.To, To: a.To, Text: a.Text, Hops: in.Hops + 1}) {
				n.Trace.Log(in.To, "dropped", "repeat of an earlier message")
				return "", errors.New("you already sent exactly that; do not repeat yourself")
			}
			n.Memory.Add(in.To, "you told "+a.To+": "+a.Text)
			return "queued for " + a.To, nil
		},
	}
}

func done(answer *string) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "done", Description: "Give the final answer.",
			Schema: kit.Object(map[string]kit.Schema{"answer": kit.String("final answer")}, "answer")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var a struct{ Answer string }
			if err := json.Unmarshal(raw, &a); err != nil || a.Answer == "" {
				return "", errors.New("answer must not be empty")
			}
			*answer = a.Answer
			return "recorded", nil
		},
	}
}
