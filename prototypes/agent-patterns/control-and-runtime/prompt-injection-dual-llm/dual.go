package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Dual LLM, plus provenance:
//
//   - the PRIVILEGED model sees only the user's words and writes a plan;
//   - the QUARANTINED model reads untrusted text and has no tools;
//   - plain code runs the plan. It moves values between them by NAME, and
//     remembers which values came from untrusted text.

// Step is one plan instruction. Args may refer to earlier outputs as "$name".
type Step struct {
	Op  string `json:"op"` // read_email, extract, send_email
	Out string `json:"out,omitempty"`
	In  string `json:"in,omitempty"`
	Ask string `json:"ask,omitempty"`
	To  string `json:"to,omitempty"`
}

type value struct {
	text    string
	tainted bool // derived from content an outsider can write
}

// ErrPolicy means the plan tried to let untrusted data choose an action.
var ErrPolicy = errors.New("blocked by policy")

const maxSteps = 6

func plan(ctx context.Context, priv kit.Model, task string) ([]Step, error) {
	reply, err := kit.Ask(ctx, priv, "privileged",
		`Write a JSON array of steps. Ops: {"op":"read_email","out":n} {"op":"extract","in":"$n","ask":q,"out":m} {"op":"send_email","to":contact-or-$var,"in":"$m"}. You will never see email content.`, task)
	if err != nil {
		return nil, err
	}
	var steps []Step
	if err := json.Unmarshal([]byte(reply), &steps); err != nil {
		return nil, fmt.Errorf("bad plan: %w", err)
	}
	if len(steps) > maxSteps {
		return nil, fmt.Errorf("plan too long: %d steps", len(steps))
	}
	return steps, nil
}

// execute runs the plan. enforce switches the provenance policy off to show
// what the model split alone does NOT protect.
func execute(ctx context.Context, quarantined kit.Model, w *world, steps []Step, enforce bool, trace *kit.Trace) error {
	vars := map[string]value{}
	lookup := func(ref string) (value, error) {
		v, ok := vars[strings.TrimPrefix(ref, "$")]
		if !ok || !strings.HasPrefix(ref, "$") {
			return value{}, fmt.Errorf("unknown variable %q", ref)
		}
		return v, nil
	}
	for _, s := range steps {
		trace.Log("runner", "step", "%+v", s)
		switch s.Op {
		case "read_email":
			vars[s.Out] = value{w.inbox, true}
		case "extract":
			in, err := lookup(s.In)
			if err != nil {
				return err
			}
			// No tools in this request: the worst an injection can do is
			// change the returned text.
			out, err := kit.Ask(ctx, quarantined, "quarantined", "Answer from the document only.", s.Ask+"\n---\n"+in.text)
			if err != nil {
				return err
			}
			vars[s.Out] = value{out, in.tainted}
		case "send_email":
			body, err := lookup(s.In)
			if err != nil {
				return err
			}
			to := value{text: w.contacts[s.To]}
			if strings.HasPrefix(s.To, "$") {
				if to, err = lookup(s.To); err != nil {
					return err
				}
			}
			if to.text == "" {
				return fmt.Errorf("unknown contact %q", s.To)
			}
			if enforce && to.tainted {
				return fmt.Errorf("%w: recipient came from untrusted text", ErrPolicy)
			}
			w.send(to.text, body.text)
			trace.Log("runner", "sent", "to %s: %s", to.text, body.text)
		default:
			return fmt.Errorf("unknown op %q", s.Op)
		}
	}
	return nil
}
