// Package domain holds the types of test-case generation.
package domain

import "strings"

// Dimension is one way in which users differ.
type Dimension struct {
	Name   string
	Values []string
}

// Tuple picks one value per dimension, in dimension order.
type Tuple []string

func (t Tuple) String() string { return "(" + strings.Join(t, ", ") + ")" }

// Case is a generated query and the tuple it came from.
type Case struct {
	Tuple Tuple
	Query string
}
