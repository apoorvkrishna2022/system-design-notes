package main

import (
	"slices"
	"sync"
)

// Procedure is a sequence of tool names that once worked for a kind of task.
type Procedure struct {
	Name     string
	Steps    []string
	Version  int
	Uses     int
	Disabled bool // failed on last use
}

// SkillRepository stores procedures. In production: a skills folder or table.
type SkillRepository interface {
	Get(name string) (Procedure, bool)
	Save(p Procedure)
}

type memorySkills struct {
	mu sync.Mutex
	m  map[string]Procedure
}

func newSkills() *memorySkills { return &memorySkills{m: map[string]Procedure{}} }

func (r *memorySkills) Get(name string) (Procedure, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.m[name]
	p.Steps = slices.Clone(p.Steps)
	return p, ok
}

func (r *memorySkills) Save(p Procedure) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.Steps = slices.Clone(p.Steps)
	r.m[p.Name] = p
}
