// Package service runs a crew's tasks in order, each by its role.
package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/domain"
	"prototypes/agent-patterns/multi-agent/role-play-crew/internal/repository"
)

// ErrOffRole means a role kept breaking its rule.
var ErrOffRole = errors.New("role kept producing unacceptable work")

// Check inspects a task's output against the context it was given.
type Check func(context, output string) error

// Crew is the team.
type Crew struct {
	Model   kit.Model
	Roles   map[string]domain.Role
	Checks  map[string]Check // by task id
	Outputs repository.Outputs
}

// Kickoff runs the tasks and returns the last output.
func (c Crew) Kickoff(ctx context.Context, tasks []domain.Task) (string, error) {
	last := ""
	for _, t := range tasks {
		role, ok := c.Roles[t.Role]
		if !ok {
			return "", fmt.Errorf("task %s: no role %q", t.ID, t.Role)
		}
		var material strings.Builder
		for _, id := range t.Needs {
			v, ok := c.Outputs.Get(id)
			if !ok {
				return "", fmt.Errorf("task %s needs %s, which has not run", t.ID, id)
			}
			fmt.Fprintf(&material, "\n[%s]\n%s", id, v)
		}
		system := fmt.Sprintf("You are the %s. Goal: %s. Background: %s.", role.Title, role.Goal, role.Backstory)
		base := t.Description
		if material.Len() > 0 {
			base += "\nMaterial from colleagues:" + material.String()
		}
		prompt, done := base, false
		var problem error
		for range 3 {
			out, err := agent.Run(ctx, c.Model, agent.Agent{Name: role.Name, System: system}, prompt)
			if err != nil {
				return "", err
			}
			if check := c.Checks[t.ID]; check != nil {
				if problem = check(material.String(), out); problem != nil {
					prompt = base + "\nYour last draft was rejected: " + problem.Error()
					continue
				}
			}
			c.Outputs.Put(t.ID, out)
			last, done = out, true
			break
		}
		if !done {
			return "", fmt.Errorf("%w: task %s: %v", ErrOffRole, t.ID, problem)
		}
	}
	return last, nil
}

func numbers(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsDigit(r) })
}

// NoNewNumbers rejects figures that are not in the material. A persona asked to
// be persuasive tends to invent them.
func NoNewNumbers(material, out string) error {
	known := numbers(material)
	for _, n := range numbers(out) {
		if !slices.Contains(known, n) {
			return fmt.Errorf("the figure %s is not in the research notes", n)
		}
	}
	return nil
}
