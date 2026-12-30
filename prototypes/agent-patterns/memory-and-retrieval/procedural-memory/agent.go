package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const maxSteps = 8

// desk is the simulated returns system. needApproval models a policy change.
type desk struct {
	done         []string
	needApproval bool
}

func (d *desk) refunded() bool { return slices.Contains(d.done, "refund") }

func (d *desk) tools() *kit.Registry {
	tool := func(name string, requires ...string) kit.Tool {
		return kit.Tool{ToolDef: kit.ToolDef{Name: name, Schema: kit.Object(nil)},
			Run: func(context.Context, json.RawMessage) (string, error) {
				need := requires
				if name == "refund" && d.needApproval {
					need = append(slices.Clone(need), "approve")
				}
				for _, r := range need {
					if !slices.Contains(d.done, r) {
						return "", fmt.Errorf("%s needs %s first", name, r)
					}
				}
				d.done = append(d.done, name)
				return name + " ok", nil
			}}
	}
	return kit.NewRegistry(tool("verify_order"), tool("approve", "verify_order"), tool("refund", "verify_order"))
}

// Run describes how one task was carried out.
type Run struct {
	Replayed, OK bool
	ModelCalls   int
	Version      int
}

var errFailed = errors.New("task not completed")

// handle replays a known procedure without the model, and plans with the model
// only when there is none or it has stopped working.
func handle(ctx context.Context, m kit.Model, repo SkillRepository, d *desk, tr *kit.Trace) (Run, error) {
	const name = "refund-an-order"
	var out Run
	reg := d.tools()
	p, known := repo.Get(name)
	if known && !p.Disabled {
		for _, step := range p.Steps {
			res := reg.Execute(ctx, kit.NewCall(step, "{}"))
			tr.Log("", "replay", "%s -> %s", step, res.Content)
			if res.IsError {
				p.Disabled = true
				repo.Save(p)
				break
			}
		}
		if d.refunded() {
			p.Uses++
			repo.Save(p)
			return Run{Replayed: true, OK: true, Version: p.Version}, nil
		}
	}

	// Steps already done in the failed replay stay done, and the model is told.
	task := "Refund order A-17."
	if len(d.done) > 0 {
		task += " Already done: " + strings.Join(d.done, ", ") + "."
	}
	msgs := []kit.Message{kit.User(task)}
	for range maxSteps {
		resp, err := m.Complete(ctx, kit.Request{Agent: "planner", System: "Use the tools, one at a time.", Messages: msgs, Tools: reg.Defs()})
		if err != nil {
			return out, err
		}
		if err := resp.Err(); err != nil {
			return out, err
		}
		out.ModelCalls++
		msgs = append(msgs, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			break
		}
		msgs = append(msgs, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	if !d.refunded() { // verified against the system, not the model's word
		return out, errFailed
	}
	out.OK, out.Version = true, p.Version+1
	repo.Save(Procedure{Name: name, Steps: d.done, Version: out.Version}) // only successful steps
	return out, nil
}

func run(ctx context.Context, w io.Writer, model kit.Model) ([]Run, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 16})
	m := kit.Traced(kit.Limit(model, budget), tr)
	repo := newSkills()
	var out []Run
	for i, changed := range []bool{false, false, true, true} {
		tr.Section("request %d (approval required: %t)", i+1, changed)
		r, err := handle(ctx, m, repo, &desk{needApproval: changed}, tr)
		if err != nil {
			return out, err
		}
		tr.Log("", "outcome", "replayed=%t model-calls=%d skill-v%d", r.Replayed, r.ModelCalls, r.Version)
		out = append(out, r)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return out, nil
}
