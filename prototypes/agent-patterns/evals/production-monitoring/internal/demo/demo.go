// Package demo is the narrated run.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/production-monitoring/internal/domain"
	"prototypes/agent-patterns/evals/production-monitoring/internal/repository"
	"prototypes/agent-patterns/evals/production-monitoring/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const (
	total, shiftAt = 200, 170
	limit          = 0.15
)

// request is the simulated traffic: after shiftAt, refund questions surge.
func request(i int) (topic, input string) {
	topics := []string{"login", "login", "billing", "billing", "refund"}
	topic = topics[i%len(topics)]
	if i >= shiftAt && i%10 < 7 {
		topic = "refund"
	}
	input = map[string]string{"login": "I cannot sign in.", "billing": "Explain this charge. I am sam@example.com.", "refund": "I want a refund."}[topic]
	return topic, input
}

// Script is the fake. The assistant handles everything except refunds after the
// shift, where it goes vague, refuses or echoes an address. The judge's
// verdicts are scripted by one rule: a reply without a next step fails.
func Script() kit.Model {
	f := kit.NewFake()
	for i := range total {
		topic, _ := request(i)
		reply := "Open the " + topic + " page and follow the steps."
		if i >= shiftAt && topic == "refund" {
			reply = []string{"Refunds are a thing that exists.", "I cannot help with refunds.", "Sent to pat@example.com."}[i%3]
		}
		f.On("assistant", kit.Say(reply))
	}
	judge := func(req kit.Request) (*kit.Response, error) {
		if strings.Contains(req.Messages[0].Text, "Open the ") {
			return kit.Say("PASS")(req)
		}
		return kit.Say("FAIL")(req)
	}
	f.On("judge")
	for range total {
		f.On("judge", judge)
	}
	return f
}

// Run streams requests through the assistant and the monitor.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 2 * total})
	model := kit.Limit(m, budget)
	traces, queue := repository.NewRing(total), &repository.Queue{}
	mon := service.NewMonitor(traces, queue, model, 0.2, limit, 20)
	baseline, current := map[string]int{}, map[string]int{}
	bad, judged := 0, 0
	t.Section("online evaluation of %d requests, judge samples about 20%%", total)
	for i := range total {
		topic, input := request(i)
		reply, err := kit.Ask(ctx, model, "assistant", "You are a support assistant. Name the next step.", input)
		if err != nil {
			return err
		}
		tr, alert, err := mon.Observe(ctx, domain.Trace{ID: fmt.Sprintf("req-%03d", i), Topic: topic, Input: input, Reply: reply})
		if err != nil {
			return err
		}
		if len(tr.Flags) > 0 || (tr.Judged && !tr.JudgePass) {
			bad++
		}
		if tr.Judged {
			judged++
		}
		if i < shiftAt {
			baseline[topic]++
		} else {
			current[topic]++
		}
		if alert != nil {
			t.Log("", "ALERT", "at request %d: %s %.0f%% over the last 20", alert.At, alert.Metric, 100*alert.Value)
			t.Log("", "latest", "%s flags=%v judged=%t | %s -> %s", tr.ID, tr.Flags, tr.Judged, tr.Input, tr.Reply)
		}
	}
	t.Section("summary")
	overall := float64(bad) / total
	t.Log("", "naive", "whole-run bad rate %.1f%%, limit %.0f%%: whole-run average breaches it: %t", 100*overall, 100*limit, overall > limit)
	t.Log("", "judge", "%d/%d traces judged", judged, total)
	t.Log("", "drift", "topic PSI after request %d = %.2f, mix before %v after %v", shiftAt, service.PSI(baseline, current), baseline, current)
	items := queue.All()
	t.Log("", "review", "%d traces queued for a person; first three:", len(items))
	for _, it := range items[:min(3, len(items))] {
		t.Log("", "item", "%s [%s] flags=%v | %s", it.ID, it.Topic, it.Flags, it.Reply)
	}
	t.Log("", "budget", "%s", budget)
	return nil
}
