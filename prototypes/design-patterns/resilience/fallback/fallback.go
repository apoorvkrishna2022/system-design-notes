package main

import (
	"context"
	"errors"
	"fmt"
)

// Source is one way of producing an answer, best first.
type Source[T any] struct {
	Name string
	Get  func(context.Context) (T, error)
}

type Result[T any] struct {
	Value    T
	From     string
	Degraded bool  // true when the answer is not from the first choice
	Cause    error // why better sources were skipped: log and alert on this
}

// First tries each source in order and returns the first success.
func First[T any](ctx context.Context, sources ...Source[T]) (Result[T], error) {
	var causes error
	for i, s := range sources {
		v, err := s.Get(ctx)
		if err == nil {
			return Result[T]{Value: v, From: s.Name, Degraded: i > 0, Cause: causes}, nil
		}
		causes = errors.Join(causes, fmt.Errorf("%s: %w", s.Name, err))
	}
	return Result[T]{}, causes
}
