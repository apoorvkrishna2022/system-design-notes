// Package repository provides windows of logs. In production: a metrics store.
package repository

import (
	"math/rand/v2"

	"prototypes/agent-patterns/evals/drift-detection/internal/domain"
)

// Logs returns the launch window, the current one and the probes.
type Logs interface {
	Reference() domain.Window
	Current() domain.Window
	Probes() []domain.Probe
}

// Memory generates seeded synthetic windows.
type Memory struct{ ref, cur domain.Window }

// NewMemory builds them. The current window has the same MEAN score as the
// reference but has split into very good and very bad answers.
func NewMemory() *Memory {
	r := rand.New(rand.NewPCG(1, 2))
	gen := func(name string, n int, score func() float64, billing int, texts []string) domain.Window {
		w := domain.Window{Name: name}
		for i := range n {
			w.Scores = append(w.Scores, score())
			intent := "shipping"
			if i%10 < billing {
				intent = "billing"
			}
			w.Intents = append(w.Intents, intent)
			w.Texts = append(w.Texts, texts[i%len(texts)])
		}
		return w
	}
	old := []string{"where is my order", "when will the parcel arrive", "change my delivery address"}
	return &Memory{
		ref: gen("launch", 500, func() float64 { return 0.7 + 0.1*r.NormFloat64() }, 2, old),
		cur: gen("this week", 500, func() float64 {
			if r.IntN(2) == 0 {
				return 0.95 + 0.02*r.NormFloat64()
			}
			return 0.45 + 0.05*r.NormFloat64()
		}, 6, append(old[:1:1], "crypto payment stuck on the blockchain", "wallet charged twice for token")),
	}
}

// Reference implements Logs.
func (m *Memory) Reference() domain.Window { return m.ref }

// Current implements Logs.
func (m *Memory) Current() domain.Window { return m.cur }

// Probes implements Logs.
func (m *Memory) Probes() []domain.Probe {
	return []domain.Probe{
		{Prompt: "Reply with JSON {\"ok\":true} and nothing else.", Baseline: `{"ok":true}`},
		{Prompt: "What is 17 + 25? Number only.", Baseline: "42"},
		{Prompt: "Capital of France? One word.", Baseline: "Paris"},
	}
}
