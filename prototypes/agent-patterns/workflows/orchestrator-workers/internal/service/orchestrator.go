// Package service is orchestrator-workers: a central model decides AT RUN TIME
// which subtasks exist, workers carry them out, and the results are combined.
// Unlike sectioning, the code does not know the subtasks in advance, so it must
// treat the plan as untrusted input.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/orchestrator-workers/internal/repository"
)

// Task is one delegated piece of work.
type Task struct {
	File        string `json:"file"`
	Instruction string `json:"instruction"`
}

type plan struct {
	Tasks []Task `json:"tasks"`
}

var planSchema = kit.Object(map[string]kit.Schema{
	"tasks": kit.Array("one per file to change", kit.Object(map[string]kit.Schema{
		"file": kit.String("path"), "instruction": kit.String("what to change"),
	}, "file", "instruction")),
}, "tasks")

const (
	maxTasks    = 5
	maxPlans    = 2
	maxAttempts = 2 // per worker
)

// ErrNotDone means the goal check still fails, so nothing was committed.
var ErrNotDone = errors.New("goal not reached; nothing committed")

// Rename renames an identifier across a project.
type Rename struct {
	Model    kit.Model
	Files    repository.Files
	Trace    *kit.Trace
	From, To string
	// Parallel is how many workers run at once; 0 means all of them.
	Parallel int
}

// Run plans, delegates, verifies and only then commits.
func (r Rename) Run(ctx context.Context) (string, error) {
	tasks, err := r.plan(ctx)
	if err != nil {
		return "", err
	}
	results := make([]string, len(tasks))
	errs := make([]error, len(tasks))
	var wg sync.WaitGroup // tasks name distinct files, so workers cannot conflict
	limit := r.Parallel
	if limit <= 0 {
		limit = len(tasks)
	}
	slots := make(chan struct{}, limit)
	for i, t := range tasks {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			results[i], errs[i] = r.work(ctx, t)
		})
	}
	wg.Wait()

	changes := map[string]string{}
	for i, t := range tasks {
		if errs[i] != nil {
			return "", fmt.Errorf("%w: %s: %v", ErrNotDone, t.File, errs[i])
		}
		r.Trace.Log("worker", "ok", "%s verified", t.File)
		changes[t.File] = results[i]
	}
	// Workers can all succeed and the whole still fail, if the plan missed a
	// file. Check the goal against the project, not against the plan.
	for _, path := range r.Files.List() {
		content, ok := changes[path]
		if !ok {
			if content, err = r.Files.Read(path); err != nil {
				return "", err
			}
		}
		if strings.Contains(content, r.From) {
			return "", fmt.Errorf("%w: %s still mentions %s", ErrNotDone, path, r.From)
		}
	}
	if err := r.Files.Commit(changes); err != nil {
		return "", err
	}
	// Synthesis: the orchestrator model sees only the facts established above.
	return kit.Ask(ctx, r.Model, "orchestrator", "Summarise the finished change in one sentence.",
		fmt.Sprintf("Renamed %s to %s in %s.", r.From, r.To, strings.Join(slices.Sorted(maps.Keys(changes)), ", ")))
}

func (r Rename) plan(ctx context.Context) ([]Task, error) {
	ask := fmt.Sprintf("Rename %s to %s. Files: %s. Reply with JSON {\"tasks\":[{\"file\":..,\"instruction\":..}]}, only for files that need it.",
		r.From, r.To, strings.Join(r.Files.List(), ", "))
	var problem error
	for range maxPlans {
		prompt := ask
		if problem != nil {
			prompt += " Your previous plan was rejected: " + problem.Error()
		}
		out, err := kit.Ask(ctx, r.Model, "orchestrator", "You plan work for other agents.", prompt)
		if err != nil {
			return nil, err
		}
		var p plan
		if p, problem = r.check(out); problem == nil {
			return p.Tasks, nil
		}
		r.Trace.Log("orchestrator", "reject", "%v", problem)
	}
	return nil, fmt.Errorf("no acceptable plan: %w", problem)
}

// check validates a plan: shape, size, real and distinct files.
func (r Rename) check(out string) (plan, error) {
	var p plan
	if err := planSchema.Validate([]byte(out)); err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		return p, err
	}
	if n := len(p.Tasks); n == 0 || n > maxTasks {
		return p, fmt.Errorf("plan has %d tasks, allowed 1 to %d", n, maxTasks)
	}
	seen := map[string]bool{}
	for _, t := range p.Tasks {
		if !slices.Contains(r.Files.List(), t.File) {
			return p, fmt.Errorf("no such file %q", t.File)
		}
		if seen[t.File] {
			return p, fmt.Errorf("file %q planned twice", t.File)
		}
		seen[t.File] = true
	}
	return p, nil
}

// work gives a worker one file and nothing else: a small, clean context.
func (r Rename) work(ctx context.Context, t Task) (string, error) {
	content, err := r.Files.Read(t.File)
	if err != nil {
		return "", err
	}
	agent := "worker:" + t.File
	prompt := fmt.Sprintf("%s\nReply with the complete new file only.\n<file>\n%s\n</file>", t.Instruction, content)
	var problem string
	for range maxAttempts {
		out, err := kit.Ask(ctx, r.Model, agent, "You edit one file.", prompt+problem)
		if err != nil {
			return "", err
		}
		switch {
		case strings.Contains(out, r.From):
			problem = "\nRejected: the old name is still present."
		case strings.Count(out, "\n") != strings.Count(content, "\n"):
			problem = "\nRejected: lines were added or lost."
		default:
			return out, nil
		}
		r.Trace.Log(agent, "reject", "%s", strings.TrimSpace(problem))
	}
	return "", fmt.Errorf("worker failed %d times", maxAttempts)
}
