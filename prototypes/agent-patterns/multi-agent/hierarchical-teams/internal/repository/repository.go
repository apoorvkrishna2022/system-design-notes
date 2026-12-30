// Package repository holds the org chart and the reports filed so far.
package repository

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/hierarchical-teams/internal/domain"
)

// OrgChart looks up agents by name.
type OrgChart interface {
	Get(name string) (domain.Node, error)
}

// Reports keeps every report, for audit.
type Reports interface {
	File(domain.Report)
	All() []domain.Report
}

type chart map[string]domain.Node

// NewOrgChart rejects charts that are not a tree: a cycle would delegate forever.
func NewOrgChart(root string, nodes ...domain.Node) (OrgChart, error) {
	c := chart{}
	for _, n := range nodes {
		c[n.Name] = n
	}
	seen := map[string]bool{}
	var walk func(string) error
	walk = func(name string) error {
		if seen[name] {
			return fmt.Errorf("org chart: %q appears twice (cycle or two managers)", name)
		}
		seen[name] = true
		n, err := c.Get(name)
		if err != nil {
			return err
		}
		for _, r := range n.Reports {
			if err := walk(r); err != nil {
				return err
			}
		}
		return nil
	}
	return c, walk(root)
}

func (c chart) Get(name string) (domain.Node, error) {
	n, ok := c[name]
	if !ok {
		return n, errors.New("org chart: no agent " + name)
	}
	return n, nil
}

type reports struct {
	mu  sync.Mutex
	all []domain.Report
}

// NewReports returns an in-memory report store.
func NewReports() Reports { return &reports{} }

func (r *reports) File(x domain.Report) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.all = append(r.all, x)
}

func (r *reports) All() []domain.Report {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.all)
}
