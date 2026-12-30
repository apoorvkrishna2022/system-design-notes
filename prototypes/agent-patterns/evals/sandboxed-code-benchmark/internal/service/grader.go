// Package service runs trials and grades them. It depends on the repository
// interfaces, so a fresh or a reused sandbox can be swapped in.
package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/domain"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/minilang"
)

// stepsPerCase is the CPU limit for one test case.
const stepsPerCase = 5000

// RunCases parses source once and runs every case against it.
func RunCases(source string, cases []domain.Case) []domain.Result {
	prog, parseErr := minilang.Parse(source)
	out := make([]domain.Result, len(cases))
	for i, c := range cases {
		r := domain.Result{Case: c}
		if parseErr != nil {
			r.Detail = "parse: " + parseErr.Error()
		} else if got, err := prog.Call(c.Func, c.Args, stepsPerCase); err != nil {
			r.Detail = err.Error()
		} else {
			r.Passed = got == c.Want
			r.Detail = fmt.Sprintf("got %d, want %d", got, c.Want)
		}
		out[i] = r
	}
	return out
}

// FormatCases renders cases as the text of the workspace test file.
func FormatCases(cases []domain.Case) string {
	var b strings.Builder
	for _, c := range cases {
		args := make([]string, len(c.Args))
		for i, a := range c.Args {
			args[i] = strconv.FormatInt(a, 10)
		}
		fmt.Fprintf(&b, "%s(%s) = %d\n", c.Func, strings.Join(args, ","), c.Want)
	}
	return b.String()
}

// ParseCases reads the workspace test file, which the agent may have edited.
func ParseCases(text string) ([]domain.Case, error) {
	var out []domain.Case
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		call, want, ok := strings.Cut(line, "=")
		name, rest, ok2 := strings.Cut(strings.TrimSpace(call), "(")
		rest, ok3 := strings.CutSuffix(rest, ")")
		if !ok || !ok2 || !ok3 {
			return nil, errors.New("bad test line: " + line)
		}
		c := domain.Case{Func: name}
		var err error
		if c.Want, err = strconv.ParseInt(strings.TrimSpace(want), 10, 64); err != nil {
			return nil, err
		}
		for _, a := range strings.Split(rest, ",") {
			n, err := strconv.ParseInt(strings.TrimSpace(a), 10, 64)
			if err != nil {
				return nil, err
			}
			c.Args = append(c.Args, n)
		}
		out = append(out, c)
	}
	return out, nil
}

// ValidateTask checks the task itself before any model is scored on it: the
// buggy code must fail every FailToPass case and pass every PassToPass case.
// A task that fails this check measures nothing.
func ValidateTask(t domain.Task) error {
	if n := domain.Passed(RunCases(t.Buggy, t.FailToPass)); n != 0 {
		return fmt.Errorf("task %s: %d FailToPass cases already pass on the buggy code", t.ID, n)
	}
	if n := domain.Passed(RunCases(t.Buggy, t.PassToPass)); n != len(t.PassToPass) {
		return fmt.Errorf("task %s: only %d/%d PassToPass cases pass on the buggy code", t.ID, n, len(t.PassToPass))
	}
	return nil
}
