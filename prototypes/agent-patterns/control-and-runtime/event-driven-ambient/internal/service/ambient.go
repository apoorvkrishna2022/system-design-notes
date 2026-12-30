// Package service is the ambient agent: it consumes events and decides what,
// if anything, to do.
package service

import (
	"context"
	"encoding/json"
	"strings"

	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// decision is the model's triage answer.
type decision struct {
	Action string `json:"action"` // ignore, notify, question, review
	Text   string `json:"text"`
}

var decisionSchema = kit.Object(map[string]kit.Schema{
	"action": kit.Enum("what to do", "ignore", "notify", "question", "review"),
	"text":   kit.String("message or draft"),
}, "action", "text")

// Stats counts what happened to the events.
type Stats struct {
	Handled, Duplicate, Own, Throttled, DeadLetter, Ignored int
}

// Agent triages events. Nothing it produces leaves the system by itself: the
// most it can do is put an item in the inbox.
type Agent struct {
	Self      string // the agent's own address
	PerSender int    // model calls allowed per sender
	Model     kit.Model
	Inbox     repository.Inbox
	Seen      repository.Processed
	Trace     *kit.Trace

	Stats Stats
	used  map[string]int
}

// Run drains events until the channel closes or ctx ends. One consumer keeps
// the order of events and makes Stats safe.
func (a *Agent) Run(ctx context.Context, events <-chan domain.Event) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case e, ok := <-events:
			if !ok {
				return nil
			}
			a.handle(ctx, e)
		}
	}
}

func (a *Agent) handle(ctx context.Context, e domain.Event) {
	// Cheap filters first: every event that reaches the model costs money.
	switch {
	case !a.Seen.Claim(e.ID):
		a.Stats.Duplicate++
		a.Trace.Log("", "skip", "%s redelivered", e.ID)
		return
	case e.From == a.Self:
		a.Stats.Own++ // otherwise the agent answers itself for ever
		a.Trace.Log("", "skip", "%s is my own message", e.ID)
		return
	}
	if a.used == nil {
		a.used = map[string]int{}
	}
	if a.used[e.From] >= a.PerSender {
		a.Stats.Throttled++
		a.Trace.Log("", "skip", "%s: %s is over its limit", e.ID, e.From)
		return
	}
	a.used[e.From]++

	d, err := a.triage(ctx, e)
	if err != nil {
		a.Stats.DeadLetter++
		a.Inbox.Add(domain.Item{EventID: e.ID, Kind: domain.Notify, Text: "could not process: " + e.Subject})
		a.Trace.Log("", "dead", "%s: %v", e.ID, err)
		return
	}
	a.Stats.Handled++
	if d.Action == "ignore" {
		a.Stats.Ignored++
		return
	}
	a.Inbox.Add(domain.Item{EventID: e.ID, Kind: domain.Kind(d.Action), Text: d.Text})
}

// triage asks once, and once more if the answer is unusable.
func (a *Agent) triage(ctx context.Context, e domain.Event) (d decision, err error) {
	prompt := "Triage this email. From: " + e.From + " Subject: " + e.Subject
	for range 2 {
		var reply string
		reply, err = kit.Ask(ctx, a.Model, "triage", `Reply as JSON {"action":"ignore|notify|question|review","text":""}`, prompt)
		if err != nil {
			continue
		}
		raw := []byte(strings.TrimSpace(reply))
		if err = decisionSchema.Validate(raw); err == nil {
			return d, json.Unmarshal(raw, &d)
		}
	}
	return d, err
}
