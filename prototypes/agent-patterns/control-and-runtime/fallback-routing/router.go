package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Tier is one model with its price and its own circuit breaker.
type Tier struct {
	Name     string
	Model    kit.Model
	InPrice  float64 // per million input tokens (illustrative)
	OutPrice float64
	Breaker  *Breaker
}

// Breaker stops calling a model that keeps failing. closed -> (threshold
// failures) -> open -> (cooldown) -> one probe -> closed or open again.
type Breaker struct {
	Threshold int
	Cooldown  time.Duration
	Now       func() time.Time

	mu       sync.Mutex
	failures int
	openedAt time.Time
}

// Allow reports whether a call may be made now.
func (b *Breaker) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.Threshold {
		return true
	}
	if b.Now().Sub(b.openedAt) >= b.Cooldown {
		b.openedAt = b.Now() // admit this probe, hold others back
		return true
	}
	return false
}

// Report records the result of a call.
func (b *Breaker) Report(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ok {
		b.failures = 0
		return
	}
	if b.failures++; b.failures >= b.Threshold {
		b.openedAt = b.Now()
	}
}

// Meter adds up what was spent.
type Meter struct {
	Calls int
	Cost  float64
}

// Totals is what an invoice reader must return.
type Totals struct {
	Subtotal int `json:"subtotal"`
	Tax      int `json:"tax"`
	Total    int `json:"total"`
}

// verify checks an answer without knowing the right one: the numbers must add
// up and each must appear in the document. Passing does not mean correct.
func verify(doc, reply string) (Totals, error) {
	var t Totals
	if err := json.Unmarshal([]byte(reply), &t); err != nil {
		return t, errors.New("not JSON")
	}
	if t.Subtotal+t.Tax != t.Total {
		return t, fmt.Errorf("%d + %d != %d", t.Subtotal, t.Tax, t.Total)
	}
	words := strings.Fields(doc)
	for _, n := range []int{t.Subtotal, t.Tax, t.Total} {
		found := false
		for _, w := range words {
			found = found || w == strconv.Itoa(n)
		}
		if !found {
			return t, fmt.Errorf("%d is not in the document", n)
		}
	}
	return t, nil
}

var errAllFailed = errors.New("no tier produced an accepted answer")

// cascade tries tiers from cheapest to strongest. It moves up when a call
// fails, is refused, or the answer does not pass check.
func cascade(ctx context.Context, tiers []*Tier, meter *Meter, trace *kit.Trace, doc string, check func(string, string) (Totals, error)) (Totals, error) {
	for _, tier := range tiers {
		if !tier.Breaker.Allow() {
			trace.Log(tier.Name, "skip", "circuit open")
			continue
		}
		meter.Calls++
		resp, err := tier.Model.Complete(ctx, kit.Request{Agent: tier.Name,
			System:   `Reply as JSON {"subtotal":0,"tax":0,"total":0} for the invoice due now.`,
			Messages: []kit.Message{kit.User(doc)}})
		tier.Breaker.Report(err == nil) // a refusal is not an outage
		if err != nil {
			trace.Log(tier.Name, "failed", "%v", err)
			if ctx.Err() != nil {
				return Totals{}, ctx.Err()
			}
			continue
		}
		u := resp.Usage
		meter.Cost += (float64(u.InputTokens)*tier.InPrice + float64(u.OutputTokens)*tier.OutPrice) / 1e6
		if err := resp.Err(); err != nil {
			trace.Log(tier.Name, "stop", "%v", err)
			continue
		}
		t, err := check(doc, resp.Message.Text)
		if err != nil {
			trace.Log(tier.Name, "reject", "%s: %v", resp.Message.Text, err)
			continue
		}
		trace.Log(tier.Name, "accept", "%s", resp.Message.Text)
		return t, nil
	}
	return Totals{}, errAllFailed
}

// route is cost-based routing decided BEFORE any call: documents known to be
// hard skip the cheap tier.
func route(doc string, cheap, strong *Tier) []*Tier {
	if strings.Contains(doc, "PREVIOUS") {
		return []*Tier{strong}
	}
	return []*Tier{cheap, strong}
}
