package main

import (
	"slices"
	"strings"
)

// Spec is a business rule as a value. It can test an object in memory AND
// describe itself as a query, so both paths stay in agreement.
type Spec[T any] interface {
	IsSatisfiedBy(T) bool
	SQL() (where string, args []any) // parameterised; never splice values in
}

type leaf[T any] struct {
	match func(T) bool
	where string
	args  []any
}

func (l leaf[T]) IsSatisfiedBy(v T) bool { return l.match(v) }
func (l leaf[T]) SQL() (string, []any)   { return l.where, l.args }

// New builds a primitive rule. where must be a constant written by a
// programmer; user input belongs in args.
func New[T any](match func(T) bool, where string, args ...any) Spec[T] {
	return leaf[T]{match, where, args}
}

type combined[T any] struct {
	all   bool // true = AND, false = OR
	parts []Spec[T]
}

func And[T any](parts ...Spec[T]) Spec[T] { return combined[T]{true, parts} }
func Or[T any](parts ...Spec[T]) Spec[T]  { return combined[T]{false, parts} }

func (c combined[T]) IsSatisfiedBy(v T) bool {
	for _, p := range c.parts {
		if p.IsSatisfiedBy(v) != c.all {
			return !c.all // short circuit
		}
	}
	return c.all
}

func (c combined[T]) SQL() (string, []any) {
	if len(c.parts) == 0 { // AND of nothing is true, OR of nothing is false
		if c.all {
			return "TRUE", nil
		}
		return "FALSE", nil
	}
	var clauses []string
	var args []any
	for _, p := range c.parts {
		w, a := p.SQL()
		clauses = append(clauses, w)
		args = append(args, a...)
	}
	op := " OR "
	if c.all {
		op = " AND "
	}
	return "(" + strings.Join(clauses, op) + ")", args
}

type not[T any] struct{ inner Spec[T] }

func Not[T any](s Spec[T]) Spec[T]      { return not[T]{s} }
func (n not[T]) IsSatisfiedBy(v T) bool { return !n.inner.IsSatisfiedBy(v) }
func (n not[T]) SQL() (string, []any) {
	w, a := n.inner.SQL()
	return "NOT (" + w + ")", a
}

// Select filters an in-memory collection.
func Select[T any](items []T, s Spec[T]) []T {
	return slices.DeleteFunc(slices.Clone(items), func(v T) bool { return !s.IsSatisfiedBy(v) })
}
