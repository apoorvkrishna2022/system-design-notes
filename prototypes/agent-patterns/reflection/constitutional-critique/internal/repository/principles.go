// Package repository holds the written principles. Keeping them as data means
// policy can change without changing the loop (production: a versioned config
// store).
package repository

type Principle struct {
	ID   string
	Rule string
}

type Principles interface {
	All() []Principle
}

type Memory []Principle

func (m Memory) All() []Principle { return append([]Principle(nil), m...) }
