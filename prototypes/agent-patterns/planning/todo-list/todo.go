// The todo list: a repository plus the one tool that edits it. The rules live
// here, in code, because a prompt that asks nicely is not a guarantee.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
)

type Status string

const (
	Pending    Status = "pending"
	InProgress Status = "in_progress"
	Done       Status = "done"
)

type Item struct {
	Text   string `json:"text"`
	Status Status `json:"status"`
}

// TodoRepository stores the list. A real agent might keep it in a file or a
// database so that it survives restarts.
type TodoRepository interface {
	Load() []Item
	Save([]Item)
}

type memoryTodos struct {
	mu    sync.Mutex
	items []Item
}

func (m *memoryTodos) Load() []Item {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.items)
}

func (m *memoryTodos) Save(items []Item) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items = slices.Clone(items)
}

const maxItems = 10

// List enforces the invariants. Worked counts successful work tool calls since
// the current item started: an item cannot be ticked off without any.
type List struct {
	Repo   TodoRepository
	Worked int
}

// Replace takes the whole new list, as "todo_write" tools usually do, which
// lets the model reorder and add items. It may not silently drop one.
func (l *List) Replace(next []Item) error {
	if len(next) == 0 || len(next) > maxItems {
		return fmt.Errorf("list needs 1 to %d items", maxItems)
	}
	old := map[string]Status{}
	for _, it := range l.Repo.Load() {
		old[it.Text] = it.Status
	}
	seen := map[string]bool{}
	active, newlyDone := 0, 0
	for _, it := range next {
		switch {
		case strings.TrimSpace(it.Text) == "":
			return errors.New("empty item")
		case seen[it.Text]:
			return fmt.Errorf("duplicate item %q", it.Text)
		}
		seen[it.Text] = true
		if it.Status == InProgress {
			active++
		}
		if it.Status == Done && old[it.Text] != Done {
			if old[it.Text] != InProgress {
				return fmt.Errorf("%q must be in_progress before done", it.Text)
			}
			newlyDone++
		}
	}
	for text := range old {
		if !seen[text] {
			return fmt.Errorf("item %q was dropped; keep it on the list", text)
		}
	}
	if active > 1 {
		return errors.New("only one item may be in_progress")
	}
	if newlyDone > 0 && l.Worked == 0 {
		return errors.New("cannot mark done: no successful work since the item started")
	}
	for _, it := range next {
		if it.Status == InProgress && old[it.Text] != InProgress || newlyDone > 0 {
			l.Worked = 0
		}
	}
	l.Repo.Save(next)
	return nil
}

// Render is the "recitation": the list is repeated near the end of the context
// after every change, so a long run does not drift from its goal.
func (l *List) Render() string {
	marks := map[Status]string{Pending: "[ ]", InProgress: "[>]", Done: "[x]"}
	var parts []string
	for _, it := range l.Repo.Load() {
		parts = append(parts, marks[it.Status]+" "+it.Text)
	}
	return strings.Join(parts, "; ")
}

// Open counts unfinished items.
func (l *List) Open() (n int) {
	for _, it := range l.Repo.Load() {
		if it.Status != Done {
			n++
		}
	}
	return n
}

func (l *List) Tool() kit.Tool {
	item := kit.Object(map[string]kit.Schema{
		"text": kit.String("task"), "status": kit.Enum("state", string(Pending), string(InProgress), string(Done)),
	}, "text", "status")
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "todo_write", Description: "Replace the whole todo list.",
			Schema: kit.Object(map[string]kit.Schema{"items": kit.Array("all items", item)}, "items")},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ Items []Item }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if err := l.Replace(in.Items); err != nil {
				return "", err
			}
			return l.Render(), nil
		},
	}
}
