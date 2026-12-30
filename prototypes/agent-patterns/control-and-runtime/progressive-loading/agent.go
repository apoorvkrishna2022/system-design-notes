package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"prototypes/agent-patterns/control-and-runtime/progressive-loading/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// search ranks deferred tools by how many query words appear in the name or
// description. A vague description is therefore a tool nobody finds.
func search(catalog []kit.Tool, query string, limit int) []kit.Tool {
	q := words(query)
	score := func(t kit.Tool) (n int) {
		text := words(t.Name + " " + t.Description)
		for _, w := range q {
			if slices.Contains(text, w) {
				n++
			}
		}
		return n
	}
	var hits []kit.Tool
	for _, t := range catalog {
		if score(t) > 0 {
			hits = append(hits, t)
		}
	}
	slices.SortStableFunc(hits, func(a, b kit.Tool) int { return score(b) - score(a) })
	return hits[:min(limit, len(hits))]
}

// session holds what has been disclosed so far.
type session struct {
	active *kit.Registry // what the model may currently call
}

// newSession puts only three small tools in the prompt. Tool definitions found
// by search are added to the next request.
func newSession(skills repository.Skills, catalog []kit.Tool) *session {
	s := &session{}
	str := func(fields ...string) kit.Schema {
		props := map[string]kit.Schema{}
		for _, f := range fields {
			props[f] = kit.String(f)
		}
		return kit.Object(props, fields...)
	}
	type in struct{ Name, Path, Query string }
	tool := func(name, desc string, schema kit.Schema, f func(in) (string, error)) kit.Tool {
		return kit.Tool{ToolDef: kit.ToolDef{Name: name, Description: desc, Schema: schema},
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				var a in
				if err := json.Unmarshal(raw, &a); err != nil {
					return "", err
				}
				return f(a)
			}}
	}
	s.active = kit.NewRegistry(
		tool("load_skill", "Load a skill's instructions.", str("name"),
			func(a in) (string, error) { return skills.Body(a.Name) }),
		tool("read_skill_file", "Read a file that a skill mentions.", str("name", "path"),
			func(a in) (string, error) { return skills.File(a.Name, a.Path) }),
		tool("search_tools", "Find and enable more tools.", str("query"),
			func(a in) (string, error) {
				var names []string
				for _, t := range search(catalog, a.Query, 3) {
					// Register fails for a tool that is already enabled.
					_ = s.active.Register(t)
					names = append(names, t.Name)
				}
				if names == nil {
					return "no tool matched; try other words", nil
				}
				return "enabled: " + strings.Join(names, ", "), nil
			}),
	)
	return s
}

func (s *session) run(ctx context.Context, model kit.Model, skills repository.Skills, task string) (string, error) {
	metas, err := skills.List()
	if err != nil {
		return "", err
	}
	system := "Skills (load before use):"
	for _, m := range metas {
		system += fmt.Sprintf("\n- %s: %s", m.Name, m.Description)
	}
	history := []kit.Message{kit.User(task)}
	for {
		resp, err := model.Complete(ctx, kit.Request{System: system, Messages: history, Tools: s.active.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, nil
		}
		history = append(history, kit.Results(s.active.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
}
