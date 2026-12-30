// Package demo narrates learning across trials, memory reuse, and a failure.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/internal/shared"
	"prototypes/agent-patterns/reflection/reflexion/internal/repository"
	"prototypes/agent-patterns/reflection/reflexion/internal/service"
)

const task = "Fulfil order 1001 and ship it."

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	dir, err := os.MkdirTemp("", "reflexion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "episodes.json")

	useless := kit.NewFake().On("actor", scriptedActor, scriptedActor, scriptedActor).
		On("reflector", kit.Say("Try harder."), kit.Say("Try harder."))
	good := func() *kit.Fake {
		return kit.NewFake().On("actor", scriptedActor, scriptedActor, scriptedActor).
			On("reflector", scriptedReflector, scriptedReflector)
	}
	scenarios := []struct {
		title, file string
		fake        *kit.Fake
	}{
		{"1. Learn from failure: each trial adds a lesson", path, good()},
		{"2. A new agent, same memory file: the lessons are still there", path, good()},
		{"3. Failure: vague reflections teach nothing, so the limit stops it", path + ".vague", useless},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, s.fake, 8)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		memory := repository.NewFile(s.file, 3)
		trials, err := service.Agent{Model: model, Memory: memory, MaxTrials: 3}.Solve(ctx, task)
		for i, t := range trials {
			fmt.Fprintf(w, "trial %d: ok=%-5v %s | %s\n", i+1, t.OK, strings.Join(t.Plan, " > "), t.Feedback)
		}
		if errors.Is(err, service.ErrGaveUp) {
			fmt.Fprintln(w, "gave up:", err)
		} else if err != nil {
			return err
		}
		fmt.Fprintln(w, budget)
	}
	return nil
}
