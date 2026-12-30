// Package demo narrates learning a skill, composing on it, and rejecting bad ones.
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
	"prototypes/agent-patterns/reflection/skill-library/internal/domain"
	"prototypes/agent-patterns/reflection/skill-library/internal/repository"
	"prototypes/agent-patterns/reflection/skill-library/internal/service"
)

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	dir, err := os.MkdirTemp("", "skills-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "skills.json")

	propose := func(name, desc string, steps ...string) kit.Step {
		return kit.Say(fmt.Sprintf(`{"name":%q,"description":%q,"steps":["%s"]}`, name, desc, strings.Join(steps, `","`)))
	}
	scenarios := []struct {
		title string
		task  domain.Task
		steps []kit.Step
	}{
		{"1. Learn a skill; the first proposal fails its examples",
			domain.Task{Description: "Clean a messy title text", Examples: []domain.Example{{In: "  Hello,   World! ", Out: "hello world"}}},
			[]kit.Step{
				propose("clean_title", "Clean a title text", "lowercase", "trim"),
				propose("clean_title", "Clean a title text", "lowercase", "strip_punct", "collapse_space"),
			}},
		{"2. Later (library reloaded from disk): compose on the earlier skill",
			domain.Task{Description: "Turn a title into a URL slug", Examples: []domain.Example{{In: " Go: The  Good Parts ", Out: "go-the-good-parts"}}},
			[]kit.Step{propose("slugify_title", "Turn a title into a URL slug", "clean_title", "hyphenate")}},
		{"3. Failure: self-reference, unknown step and name takeover are all refused",
			domain.Task{Description: "Lowercase a title", Examples: []domain.Example{{In: "GO", Out: "go"}}},
			[]kit.Step{
				propose("lower_title", "Lowercase a title", "lower_title"),
				propose("lower_title", "Lowercase a title", "downcase"),
				propose("clean_title", "Lowercase a title", "lowercase"),
			}},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, kit.NewFake(s.steps...), 4)
		if err != nil {
			return err
		}
		library, err := repository.Open(path) // a fresh process would do the same
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		attempts, err := service.Learner{Model: model, Library: library, MaxAttempts: 3}.Learn(ctx, s.task)
		for i, a := range attempts {
			result := a.Error
			if result == "" {
				result = "verified and saved"
			}
			fmt.Fprintf(w, "attempt %d %v: %s\n", i+1, a.Skill.Steps, result)
		}
		if errors.Is(err, service.ErrNotLearned) {
			fmt.Fprintln(w, err)
		} else if err != nil {
			return err
		}
		fmt.Fprintf(w, "library now has %d skill(s); %s\n", len(library.All()), budget)
	}
	return nil
}
