// Package service implements a Voyager-style skill library: retrieve what was
// learned before, propose a new skill, test it, and keep it only if it passes.
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
	"prototypes/agent-patterns/reflection/skill-library/internal/domain"
	"prototypes/agent-patterns/reflection/skill-library/internal/repository"
	"prototypes/agent-patterns/reflection/skill-library/internal/retrieval"
)

var (
	ErrNotLearned = errors.New("no proposal passed verification")
	validName     = regexp.MustCompile(`^[a-z][a-z_]{2,40}$`)
)

type Learner struct {
	Model       kit.Model
	Library     repository.Skills
	MaxAttempts int
}

type Attempt struct {
	Skill domain.Skill
	Error string // empty when the skill was verified and saved
}

func (l Learner) Learn(ctx context.Context, task domain.Task) ([]Attempt, error) {
	var known strings.Builder
	for _, s := range retrieval.Top(l.Library.All(), task.Description, 3) {
		fmt.Fprintf(&known, "\n- %s: %s", s.Name, s.Description)
	}
	prompt := fmt.Sprintf("Task: %s\nExamples: %q\nPrimitives: %s\nRelevant skills you learned earlier:%s\n"+
		`Reply only with JSON: {"name": "...", "description": "...", "steps": ["..."]}`,
		task.Description, task.Examples, strings.Join(primitiveNames(), ", "), known.String())

	var attempts []Attempt
	feedback := ""
	for len(attempts) < l.MaxAttempts {
		reply, err := kit.Ask(ctx, l.Model, "learner", "Write a skill as a pipeline of steps.", prompt+feedback)
		if err != nil {
			return attempts, err
		}
		var a Attempt
		err = shared.ParseJSON(reply, &a.Skill)
		if err == nil {
			err = l.verify(task, a.Skill)
		}
		if err == nil {
			err = l.Library.Save(a.Skill)
		}
		if err != nil {
			a.Error = err.Error()
		}
		attempts = append(attempts, a)
		if err == nil {
			return attempts, nil
		}
		feedback = "\nYour last proposal failed: " + a.Error
	}
	return attempts, ErrNotLearned
}

func (l Learner) verify(task domain.Task, s domain.Skill) error {
	if _, clash := primitives[s.Name]; clash || !validName.MatchString(s.Name) {
		return fmt.Errorf("bad skill name %q", s.Name)
	}
	if len(s.Steps) == 0 || len(s.Steps) > 10 || len(s.Description) > 200 {
		return errors.New("skill needs 1-10 steps and a short description")
	}
	if len(task.Examples) == 0 {
		return errors.New("a task without examples cannot verify anything")
	}
	for _, ex := range task.Examples {
		got, err := apply(l.Library, s.Steps, ex.In, 0, new(int))
		if err != nil {
			return err
		}
		if got != ex.Out {
			return fmt.Errorf("on %q got %q, want %q", ex.In, got, ex.Out)
		}
	}
	return nil
}
