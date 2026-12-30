package minilang

import (
	"errors"
	"slices"
)

// numbers accepts either one list or several numbers.
func numbers(args []any) ([]float64, error) {
	if len(args) == 1 {
		if l, ok := args[0].([]float64); ok {
			args = nil
			for _, n := range l {
				args = append(args, n)
			}
		}
	}
	var out []float64
	for _, a := range args {
		n, ok := a.(float64)
		if !ok {
			return nil, errors.New("expected numbers")
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, errors.New("expected at least one number")
	}
	return out, nil
}

// Builtins returns sum, min and max.
func Builtins() map[string]Func {
	reduce := func(f func([]float64) float64) Func {
		return func(args []any) (any, error) {
			n, err := numbers(args)
			if err != nil {
				return nil, err
			}
			return f(n), nil
		}
	}
	return map[string]Func{
		"sum": reduce(func(n []float64) (t float64) {
			for _, v := range n {
				t += v
			}
			return t
		}),
		"min": reduce(slices.Min[[]float64]),
		"max": reduce(slices.Max[[]float64]),
	}
}
