package main

import (
	"context"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Ticket is the state every node reads and writes.
type Ticket struct {
	Text     string
	Category string
	Draft    string
	Feedback string
	Approved bool
	Revision int
}

const maxRevisions = 3

// supportGraph: classify -> specialist draft -> review, looping until the
// reviewer approves or the ticket is escalated to a person.
func supportGraph(model kit.Model) *Graph[Ticket] {
	ask := func(ctx context.Context, agent, system, prompt string) (string, error) {
		out, err := kit.Ask(ctx, model, agent, system, prompt)
		return strings.TrimSpace(out), err
	}
	draft := func(role string) Node[Ticket] {
		return func(ctx context.Context, t *Ticket) error {
			prompt := t.Text
			if t.Feedback != "" {
				prompt += "\nFix this in your reply: " + t.Feedback
			}
			out, err := ask(ctx, role, "You are the "+role+" specialist. Draft a reply.", prompt)
			t.Draft = out
			t.Revision++
			return err
		}
	}
	afterDraft := To[Ticket]("review")
	return &Graph[Ticket]{
		Start: "classify",
		Nodes: map[string]Node[Ticket]{
			"classify": func(ctx context.Context, t *Ticket) error {
				out, err := ask(ctx, "classifier", "Answer billing or technical.", t.Text)
				t.Category = strings.ToLower(out)
				return err
			},
			"billing":   draft("billing"),
			"technical": draft("technical"),
			"review": func(ctx context.Context, t *Ticket) error {
				out, err := ask(ctx, "reviewer", "Reply APPROVE or say what to fix.", t.Draft)
				t.Approved = out == "APPROVE" // anything else is not approval
				t.Feedback = out
				return err
			},
			"escalate": func(_ context.Context, t *Ticket) error {
				t.Draft = "A person will take over this ticket."
				return nil
			},
		},
		Edges: map[string]Edge[Ticket]{
			"classify": {[]string{"billing", "technical", "escalate"}, func(t *Ticket) string {
				switch t.Category {
				case "billing", "technical":
					return t.Category
				}
				return "escalate" // unknown labels never invent a route
			}},
			"billing":   afterDraft,
			"technical": afterDraft,
			"review": {[]string{End, "billing", "technical", "escalate"}, func(t *Ticket) string {
				switch {
				case t.Approved:
					return End
				case t.Revision >= maxRevisions:
					return "escalate"
				}
				return t.Category
			}},
			"escalate": To[Ticket](End),
		},
	}
}
