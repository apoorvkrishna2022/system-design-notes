package main

import (
	"cmp"
	"fmt"
)

// Context holds the variables a rule can refer to (string or int values).
type Context map[string]any

// Expr is a node of the tree. Each node knows how to interpret itself: that is
// the Interpreter pattern.
type Expr interface {
	Eval(Context) (bool, error)
}

type (
	And     struct{ L, R Expr }
	Or      struct{ L, R Expr }
	Not     struct{ E Expr }
	Compare struct {
		Field, Op string
		Value     any
	}
)

func (a And) Eval(c Context) (bool, error) {
	l, err := a.L.Eval(c)
	if err != nil || !l { // short circuit
		return false, err
	}
	return a.R.Eval(c)
}

func (o Or) Eval(c Context) (bool, error) {
	l, err := o.L.Eval(c)
	if err != nil || l {
		return l, err
	}
	return o.R.Eval(c)
}

func (n Not) Eval(c Context) (bool, error) {
	v, err := n.E.Eval(c)
	return !v && err == nil, err
}

func (x Compare) Eval(c Context) (bool, error) {
	got, ok := c[x.Field]
	if !ok {
		return false, fmt.Errorf("unknown field %q", x.Field)
	}
	var order int
	switch want := x.Value.(type) {
	case int:
		g, ok := got.(int)
		if !ok {
			return false, fmt.Errorf("field %q is %T, rule compares a number", x.Field, got)
		}
		order = cmp.Compare(g, want)
	case string:
		g, ok := got.(string)
		if !ok {
			return false, fmt.Errorf("field %q is %T, rule compares a string", x.Field, got)
		}
		order = cmp.Compare(g, want)
	}
	switch x.Op {
	case "==":
		return order == 0, nil
	case "!=":
		return order != 0, nil
	case ">":
		return order > 0, nil
	case ">=":
		return order >= 0, nil
	case "<":
		return order < 0, nil
	case "<=":
		return order <= 0, nil
	}
	return false, fmt.Errorf("unknown operator %q", x.Op)
}
