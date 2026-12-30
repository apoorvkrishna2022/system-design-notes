// Package service holds two designs of the same "edit a file" tool. The model's
// mistakes are identical; only the tool's interface differs.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/tool-design/internal/repository"
)

// Editor performs one edit.
type Editor interface {
	Edit(path, old, new string) (string, error)
}

// Sloppy accepts anything and replaces every match.
type Sloppy struct{ FS repository.FS }

// Edit implements Editor.
func (s Sloppy) Edit(p, old, new string) (string, error) {
	c, err := s.FS.Read(p)
	if err != nil {
		return "", err
	}
	s.FS.Write(p, strings.ReplaceAll(c, old, new))
	return "ok", nil
}

// Strict is "poka-yoke" (mistake-proofed): the two easy mistakes cannot be made.
type Strict struct{ FS repository.FS }

// Edit implements Editor. Errors say how to correct the call.
func (s Strict) Edit(p, old, new string) (string, error) {
	if !path.IsAbs(p) {
		return "", fmt.Errorf("path must be absolute; did you mean %s?", s.FS.Resolve(p))
	}
	c, err := s.FS.Read(p)
	if err != nil {
		return "", err
	}
	if old == "" {
		return "", errors.New("old_text must not be empty")
	}
	if n := strings.Count(c, old); n != 1 {
		return "", fmt.Errorf("old_text matches %d places, need exactly 1; include more surrounding text", n)
	}
	s.FS.Write(p, strings.Replace(c, old, new, 1))
	return "edited " + p, nil
}

// Tool exposes an Editor to the model.
func Tool(e Editor) kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "edit_file", Description: "Replace old_text with new_text in a file.",
			Schema: kit.Object(map[string]kit.Schema{
				"path": kit.String("file path"), "old_text": kit.String("text to replace"), "new_text": kit.String("replacement"),
			}, "path", "old_text", "new_text")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct {
				Path string `json:"path"`
				Old  string `json:"old_text"`
				New  string `json:"new_text"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			return e.Edit(in.Path, in.Old, in.New)
		},
	}
}

// maxSteps bounds the loop.
const maxSteps = 4

// Run is a minimal tool loop around one editor.
func Run(ctx context.Context, m kit.Model, e Editor, task string) error {
	tools := kit.NewRegistry(Tool(e))
	history := []kit.Message{kit.User(task)}
	for range maxSteps {
		resp, err := m.Complete(ctx, kit.Request{Agent: "agent", Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return nil
		}
		history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	return fmt.Errorf("no finish after %d steps", maxSteps)
}
