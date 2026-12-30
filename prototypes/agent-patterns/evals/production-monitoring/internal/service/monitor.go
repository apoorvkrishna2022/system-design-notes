// Package service runs online evaluation over live traffic.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
	"sync"

	"prototypes/agent-patterns/evals/production-monitoring/internal/domain"
	"prototypes/agent-patterns/evals/production-monitoring/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Sampled picks a stable share of traces by hashing the id, so every service
// that sees the same trace makes the same choice.
func Sampled(id string, rate float64) bool {
	h := sha256.Sum256([]byte(id))
	return float64(binary.BigEndian.Uint32(h[:4]))/(1<<32) < rate
}

// Monitor scores each finished request. It never sees a correct answer.
type Monitor struct {
	Traces     repository.Traces
	Review     *repository.Queue
	Judge      kit.Model
	SampleRate float64
	Limit      float64 // alert when the windowed bad rate exceeds this

	mu       sync.Mutex // requests finish concurrently
	window   *Window
	alerting bool
	n        int
}

// NewMonitor wires the stores and the judge.
func NewMonitor(t repository.Traces, q *repository.Queue, judge kit.Model, rate, limit float64, window int) *Monitor {
	return &Monitor{Traces: t, Review: q, Judge: judge, SampleRate: rate, Limit: limit, window: NewWindow(window)}
}

// Observe handles one trace: redact, cheap checks, sampled judge, alert. It
// returns a non-nil alert only when the rate first crosses the limit.
func (m *Monitor) Observe(ctx context.Context, t domain.Trace) (domain.Trace, *domain.Alert, error) {
	t.Flags = CheapChecks(t.Reply) // before redaction, to detect leaks
	t.Input, t.Reply = Redact(t.Input), Redact(t.Reply)
	if Sampled(t.ID, m.SampleRate) {
		// The reply is untrusted text inside the judge prompt: only an exact
		// "PASS" counts as a pass.
		verdict, err := kit.Ask(ctx, m.Judge, "judge", "Does the reply help with the request? Answer PASS or FAIL.",
			fmt.Sprintf("Request: %q\nReply: %q", t.Input, t.Reply))
		if err != nil {
			return t, nil, fmt.Errorf("judge %s: %w", t.ID, err)
		}
		t.Judged, t.JudgePass = true, strings.TrimSpace(verdict) == "PASS"
	}
	bad := len(t.Flags) > 0 || (t.Judged && !t.JudgePass)
	m.Traces.Add(t)
	if bad {
		m.Review.Push(t)
	}
	// Lock only the shared alert state, never across the slow judge call.
	m.mu.Lock()
	defer m.mu.Unlock()
	m.n++
	rate, full := m.window.Add(bad)
	var alert *domain.Alert
	if full && rate > m.Limit && !m.alerting {
		alert = &domain.Alert{At: m.n, Metric: "bad-reply rate", Value: rate}
	}
	m.alerting = full && rate > m.Limit
	return t, alert, nil
}
