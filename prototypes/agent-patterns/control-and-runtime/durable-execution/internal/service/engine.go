// Package service is a tiny durable execution engine.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/durable-execution/internal/repository"
)

// Run is one execution (or re-execution) of a workflow.
type Run struct {
	ID      string
	journal repository.Journal
	history []domain.Event
	next    int
	// Replayed and Executed count what this process did.
	Replayed, Executed int
	// CrashAfterEffect kills the process after that activity has run but
	// before its result is journalled: the worst possible moment.
	CrashAfterEffect string
}

// Open loads the history.
func Open(id string, j repository.Journal) (*Run, error) {
	h, err := j.Load()
	if err != nil {
		return nil, err
	}
	return &Run{ID: id, journal: j, history: h}, nil
}

// Activity runs fn once per workflow, however often the workflow is replayed.
// Everything non-deterministic (model calls, tools, clocks) goes through here.
// key is stable across retries, so a remote system can drop duplicates.
func Activity[T any](ctx context.Context, r *Run, name, input string, fn func(ctx context.Context, key string) (T, error)) (T, error) {
	var out T
	seq := r.next
	sum := sha256.Sum256([]byte(input))
	digest := hex.EncodeToString(sum[:8])
	if seq < len(r.history) {
		e := r.history[seq]
		if e.Name != name || e.Input != digest {
			return out, fmt.Errorf("%w: step %d was %q, code asks for %q (or its input changed)",
				domain.ErrNondeterminism, seq, e.Name, name)
		}
		r.next++
		r.Replayed++
		return out, json.Unmarshal(e.Result, &out)
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	out, err := fn(ctx, fmt.Sprintf("%s/%d", r.ID, seq))
	if err != nil {
		return out, err // nothing recorded: the next run tries again
	}
	r.Executed++
	if r.CrashAfterEffect == name {
		return out, domain.ErrCrash
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return out, err
	}
	e := domain.Event{Seq: seq, Name: name, Input: digest, Result: raw}
	if err := r.journal.Append(e); err != nil {
		return out, err
	}
	r.history = append(r.history, e)
	r.next++
	return out, nil
}
