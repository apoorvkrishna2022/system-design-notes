// Package service is the handoff loop: there is no boss, the agent that holds
// the conversation decides who holds it next.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/handoffs/internal/domain"
	"prototypes/agent-patterns/multi-agent/handoffs/internal/repository"
)

const transferPrefix = "transfer_to_"

// Peer is an agent that can own the conversation.
type Peer struct {
	System   string
	Tools    []kit.Tool
	Handoffs []string // the only agents it may transfer to
}

// Swarm runs conversations across peers.
type Swarm struct {
	Model    kit.Model
	Peers    map[string]Peer
	Entry    string
	Sessions repository.Sessions
	MaxHops  int // handoffs per user turn
}

// HumanReply is sent when the agents give up.
const HumanReply = "I am passing you to a human colleague."

// Handle processes one user message.
func (s Swarm) Handle(ctx context.Context, id, text string) (string, error) {
	sess, ok := s.Sessions.Load(id)
	if !ok {
		sess = domain.Session{ID: id, Active: s.Entry, Path: []string{s.Entry}}
	}
	sess.History = append(sess.History, kit.User(text))
	if sess.Human {
		s.Sessions.Save(sess)
		return HumanReply, nil
	}
	hops := s.MaxHops
	if hops <= 0 {
		hops = 3
	}
	visits := map[string]int{sess.Active: 1}
	for range 12 { // model calls per user turn
		peer := s.Peers[sess.Active]
		reg := kit.NewRegistry(peer.Tools...)
		for _, to := range peer.Handoffs {
			if err := reg.Register(transferTool(to)); err != nil {
				return "", err
			}
		}
		// The whole history moves with the conversation; only the system
		// prompt and the tool list change.
		resp, err := s.Model.Complete(ctx, kit.Request{Agent: sess.Active, System: peer.System, Messages: sess.History, Tools: reg.Defs()})
		if err != nil {
			return "", err
		}
		if err := resp.Err(); err != nil {
			return "", err
		}
		sess.History = append(sess.History, resp.Message)
		calls := resp.Message.ToolCalls
		if len(calls) == 0 {
			s.Sessions.Save(sess)
			return resp.Message.Text, nil
		}
		next := ""
		results := make([]kit.ToolResult, len(calls))
		for i, c := range calls {
			results[i] = reg.Execute(ctx, c) // every call must get an answer
			if to, ok := strings.CutPrefix(c.Name, transferPrefix); ok && !results[i].IsError && slices.Contains(peer.Handoffs, to) {
				if next != "" {
					results[i] = kit.ToolResult{CallID: c.ID, Content: "only one handoff per turn", IsError: true}
					continue
				}
				next = to
			}
		}
		sess.History = append(sess.History, kit.Results(results...))
		if next == "" {
			continue
		}
		hops--
		visits[next]++
		if hops < 0 || visits[next] > 2 {
			// Ping-pong: each agent thinks the other one should deal with it.
			sess.Human = true
			sess.Path = append(sess.Path, "human")
			sess.History = append(sess.History, kit.Assistant(HumanReply))
			s.Sessions.Save(sess)
			return HumanReply, nil
		}
		sess.Active = next
		sess.Path = append(sess.Path, next)
	}
	return "", fmt.Errorf("conversation %s: too many model calls in one turn", id)
}

func transferTool(to string) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: transferPrefix + to, Description: "Hand this conversation to " + to + ".", Schema: kit.Object(nil)},
		Run: func(context.Context, json.RawMessage) (string, error) {
			return "conversation transferred to " + to, nil
		},
	}
}
