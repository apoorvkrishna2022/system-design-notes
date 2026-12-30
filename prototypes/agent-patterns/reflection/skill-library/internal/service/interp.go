package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"prototypes/agent-patterns/reflection/skill-library/internal/repository"
)

// primitives are the only real code a skill can reach: pure string functions.
var primitives = map[string]func(string) string{
	"trim":           strings.TrimSpace,
	"lowercase":      strings.ToLower,
	"collapse_space": func(s string) string { return strings.Join(strings.Fields(s), " ") },
	"strip_punct": func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsPunct(r) {
				return -1
			}
			return r
		}, s)
	},
	"hyphenate": func(s string) string { return strings.ReplaceAll(s, " ", "-") },
}

func primitiveNames() []string {
	var n []string
	for k := range primitives {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

const (
	maxDepth = 5
	maxOps   = 100
)

// apply runs steps on in. Depth and operation limits stop recursive or
// exploding skills, including ones hand-edited into the file.
func apply(lib repository.Skills, steps []string, in string, depth int, ops *int) (string, error) {
	if depth > maxDepth {
		return "", errors.New("skills nested too deeply")
	}
	for _, name := range steps {
		if *ops++; *ops > maxOps {
			return "", errors.New("too many operations")
		}
		if f, ok := primitives[name]; ok {
			in = f(in)
			continue
		}
		s, ok := lib.Get(name)
		if !ok {
			return "", fmt.Errorf("unknown step %q", name)
		}
		var err error
		if in, err = apply(lib, s.Steps, in, depth+1, ops); err != nil {
			return "", err
		}
	}
	return in, nil
}
