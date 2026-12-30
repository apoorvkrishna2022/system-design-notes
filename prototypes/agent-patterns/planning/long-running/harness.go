// Long-running agent: many short sessions, each with an EMPTY context. An
// initializer writes the feature list once; every later session reads the
// files, does one feature and records what happened.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

const (
	maxFeatures = 8
	maxTurns    = 4 // model calls per session
)

var featureSchema = kit.Object(map[string]kit.Schema{
	"features": kit.Array("requirements", kit.Object(map[string]kit.Schema{
		"id": kit.String("short id"), "want": kit.String("requirement"),
		"file": kit.String("x.md"), "needs": kit.String("text the file must contain"),
	}, "id", "want", "file", "needs")),
}, "features")

type Harness struct {
	Model kit.Model
	Repo  ProgressRepository
	Trace *kit.Trace
}

// Initialize runs once and only if there is no feature list yet.
func (h *Harness) Initialize(ctx context.Context, goal string) error {
	if f, err := h.Repo.Features(); err != nil || f != nil {
		return err
	}
	text, err := kit.Ask(ctx, h.Model, "initializer",
		`Expand the goal into features. JSON only: {"features":[{"id":"...","want":"...","file":"a.md","needs":"..."}]}.`, goal)
	if err != nil {
		return err
	}
	var in struct{ Features []Feature }
	if err := planio.Decode(text, featureSchema, &in); err != nil {
		return err
	}
	if len(in.Features) == 0 || len(in.Features) > maxFeatures {
		return fmt.Errorf("need 1 to %d features", maxFeatures)
	}
	if err := h.Repo.SaveFeatures(in.Features); err != nil { // Passes is false: the schema has no such field
		return err
	}
	return h.Repo.Append(fmt.Sprintf("init: %d features listed", len(in.Features)))
}

// check is the test for one feature. It reads the real file.
func (h *Harness) check(f Feature) bool {
	s, err := h.Repo.Read(f.File)
	return err == nil && f.Needs != "" && strings.Contains(s, f.Needs)
}

func (h *Harness) writeTool() kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "write_file", Description: "Write a .md file in the workspace.",
			Schema: kit.Object(map[string]kit.Schema{"name": kit.String("file"), "content": kit.String("text")}, "name", "content")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ Name, Content string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if err := h.Repo.Write(in.Name, in.Content); err != nil {
				return "", err
			}
			return "wrote " + in.Name, nil
		},
	}
}

// Session does at most one feature. It reports done=true when all pass.
func (h *Harness) Session(ctx context.Context, n int) (done bool, err error) {
	features, err := h.Repo.Features()
	if err != nil {
		return false, err
	}
	// Smoke test first: something recorded as passing may have been broken.
	for i := range features {
		if features[i].Passes && !h.check(features[i]) {
			features[i].Passes = false
			h.Trace.Log("", "regress", "%s no longer passes", features[i].ID)
		}
	}
	next := -1
	for i, f := range features {
		if !f.Passes {
			next = i
			break
		}
	}
	if next < 0 {
		return true, nil
	}
	f := features[next]
	log, err := h.Repo.Log()
	if err != nil {
		return false, err
	}
	h.Trace.Section("session %d: fresh context, feature %s", n, f.ID)
	tools := kit.NewRegistry(h.writeTool())
	// This prompt is ALL the session knows.
	history := []kit.Message{kit.User(fmt.Sprintf("Progress log:\n%sYour one feature: %s (write %s containing %q).", log, f.Want, f.File, f.Needs))}
	var claim string
	for range maxTurns {
		var resp *kit.Response
		resp, err = h.Model.Complete(ctx, kit.Request{Agent: "coder", System: "Implement exactly one feature, then report.", Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			break // session died; the files are still there
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			claim = resp.Message.Text
			break
		}
		history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, kit.ErrBudget) {
		return false, err
	}
	features[next].Passes = h.check(f) // the claim is not evidence
	if err := h.Repo.SaveFeatures(features); err != nil {
		return false, err
	}
	verdict := "PASS"
	if !features[next].Passes {
		verdict = "FAIL"
	}
	entry := fmt.Sprintf("session %d: %s %s; agent said %q", n, f.ID, verdict, claim)
	if err != nil {
		entry = fmt.Sprintf("session %d: %s %s; session crashed: %v", n, f.ID, verdict, err)
	}
	h.Trace.Log("", "harness", "%s", entry)
	return false, h.Repo.Append(entry)
}
