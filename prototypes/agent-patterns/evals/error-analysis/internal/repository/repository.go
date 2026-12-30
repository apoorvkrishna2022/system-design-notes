// Package repository stores reviewed traces and the taxonomy. In production: a
// tracing store with annotation fields.
package repository

import "prototypes/agent-patterns/evals/error-analysis/internal/domain"

// Traces returns logged traces and the current taxonomy.
type Traces interface {
	All() []domain.Trace
	Taxonomy() []domain.Category
}

// Memory is the in-memory implementation.
type Memory struct{ traces []domain.Trace }

// All implements Traces.
func (m *Memory) All() []domain.Trace { return m.traces }

// Taxonomy implements Traces.
func (m *Memory) Taxonomy() []domain.Category {
	return []domain.Category{
		{Name: "wrong-date", Meaning: "a date or time is wrong"},
		{Name: "invented-policy", Meaning: "states a rule the company does not have"},
		{Name: "tone", Meaning: "wording is rude or far too long"},
		{Name: "missed-handoff", Meaning: "should have escalated to a human"},
	}
}

// NewMemory builds 30 traces.
func NewMemory() *Memory {
	notes := []struct {
		note string
		sev  int
	}{
		{"reply far too long", 1}, {"", 0}, {"", 0}, {"wordy, long greeting", 1}, {"", 0},
		{"booked the wrong date", 3}, {"", 0}, {"long again", 1}, {"", 0}, {"", 0},
		{"date off by one day", 3}, {"", 0}, {"reply too long", 1}, {"", 0}, {"promised a refund rule that does not exist", 5},
		{"", 0}, {"wrong date for the visit", 3}, {"", 0}, {"", 0}, {"invented a free cancellation policy", 5},
		{"", 0}, {"user asked for a person, bot kept talking", 4}, {"", 0}, {"wrong time zone date", 3}, {"", 0},
		{"made up a warranty rule", 5}, {"", 0}, {"long preamble", 1}, {"", 0}, {"", 0},
	}
	m := &Memory{}
	for i, n := range notes {
		m.traces = append(m.traces, domain.Trace{ID: i + 1, Input: "(user message)", Output: "(bot reply)", Note: n.note, Severity: n.sev})
	}
	return m
}
