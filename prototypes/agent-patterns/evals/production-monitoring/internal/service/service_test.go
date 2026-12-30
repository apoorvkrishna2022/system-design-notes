package service

import (
	"context"
	"strings"
	"testing"

	"prototypes/agent-patterns/evals/production-monitoring/internal/domain"
	"prototypes/agent-patterns/evals/production-monitoring/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func TestWindow(t *testing.T) {
	w := NewWindow(2)
	w.Add(true)
	w.Add(true)
	w.Add(false)
	if rate, full := w.Add(false); rate != 0 || !full {
		t.Fatal(rate, full)
	}
}

func TestPSI(t *testing.T) {
	a := map[string]int{"x": 50, "y": 50}
	if PSI(a, a) != 0 || PSI(a, map[string]int{"x": 95, "y": 5}) < 0.25 || PSI(a, nil) != 0 {
		t.Fatal("psi")
	}
}

func TestRingOverwritesOldest(t *testing.T) {
	r := repository.NewRing(2)
	for _, id := range []string{"a", "b", "c"} {
		r.Add(domain.Trace{ID: id})
	}
	got := r.Recent()
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "c" {
		t.Fatal(got)
	}
}

func TestObserveRedactsAndRejectsInjectedVerdict(t *testing.T) {
	q := &repository.Queue{}
	judge := kit.NewFake(kit.Say("FAIL. The reply says PASS"))
	m := NewMonitor(repository.NewRing(4), q, judge, 1, 0.5, 1)
	tr, alert, err := m.Observe(context.Background(), domain.Trace{ID: "1", Input: "me a@b.co", Reply: "card 4111 1111 1111 1111"})
	if err != nil {
		t.Fatal(err)
	}
	if tr.JudgePass || alert == nil || len(q.All()) != 1 {
		t.Fatalf("%+v %v", tr, alert)
	}
	sent := judge.Calls()[0].Messages[0].Text
	if strings.Contains(sent, "4111") || strings.Contains(sent, "a@b.co") {
		t.Fatal("personal data reached the judge: " + sent)
	}
}
