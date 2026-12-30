package service

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"prototypes/20-metrics-monitoring/internal/channel"
	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/exposition"
	"prototypes/20-metrics-monitoring/internal/queue"
	"prototypes/20-metrics-monitoring/internal/repository"
)

// NaiveStore is the simplest repository, so service tests use it.
func newQueries() (*repository.NaiveStore, *QueryService) {
	repo := &repository.NaiveStore{}
	return repo, NewQueryService(repo, domain.Second)
}

func TestQueries(t *testing.T) {
	repo, q := newQueries()
	for _, line := range []string{`m{a="1",b="x"} 1`, `m{a="2",b="x"} 2`, `m{a="1",b="y"} 3`, `n{a="1"} 4`, `m{a="q\"} ,",b="x"} 5`} {
		l, v, err := exposition.ParseLine(line)
		if err != nil {
			t.Fatal(line, err)
		}
		repo.Append(l, domain.Sample{T: 1000, V: v})
	}
	for expr, want := range map[string]float64{`sum(m)`: 11, `sum(m{a="1"})`: 4, `sum(m{a="1",b!="y"})`: 1, `count(m{b="x"})`: 3, `sum(m{a="q\"} ,"})`: 5} {
		v, err := q.Instant(expr, 2000)
		if err != nil || len(v) != 1 || v[0].V != want {
			t.Errorf("%s = %v (%v), want %v", expr, v, err, want)
		}
	}
}

func TestRateHandlesCounterReset(t *testing.T) {
	repo, q := newQueries()
	for i, v := range []float64{100, 160, 220, 30, 90} { // restart after 220
		repo.Append(domain.Labels{domain.NameLabel: "c"}, domain.Sample{T: int64(i+1) * domain.Minute, V: v})
	}
	v, err := q.Instant("rate(c[1h])", 5*domain.Minute)
	if err != nil || len(v) != 1 || math.Abs(v[0].V-210.0/240) > 1e-9 {
		t.Fatal(v, err)
	}
}

func TestAlertLifecycle(t *testing.T) {
	repo, q := newQueries()
	e, err := NewEvaluator(q, []domain.Rule{{Name: "R", Expr: "g > 5", For: domain.Minute, KeepFiringFor: 30 * domain.Second}})
	if err != nil {
		t.Fatal(err)
	}
	var states []string
	for i, v := range []float64{9, 1, 9, 9, 9, 9, 9, 1, 9, 1, 1, 1} {
		now := int64(i+1) * 20 * domain.Second
		repo.Append(domain.Labels{domain.NameLabel: "g"}, domain.Sample{T: now, V: v})
		out, err := e.Eval(now)
		if err != nil {
			t.Fatal(err)
		}
		s := "-"
		if len(out) > 0 {
			s = string(out[0].State)[:1]
		} else if len(e.States()) > 0 {
			s = "p"
		}
		states = append(states, s)
	}
	// blip, then pending for 60s, firing through a one-sample dip, resolved
	// only after 30s of quiet.
	if got := strings.Join(states, ""); got != "p-pppfffffr-" {
		t.Fatalf("states %s", got)
	}
}

func TestDedupRetryAndRestart(t *testing.T) {
	store := repository.FileOutbox{Path: filepath.Join(t.TempDir(), "o.json")}
	ch := &channel.Fake{ID: "c", Fail: 1}
	newManager := func() *Manager {
		m, err := NewManager(store, ch)
		if err != nil {
			t.Fatal(err)
		}
		m.Routes["page"], m.GroupWait = "c", 0
		return m
	}
	m := newManager()
	a := domain.Alert{Labels: domain.Labels{"alertname": "R", "severity": "page", "instance": "i"}, State: domain.Firing}
	m.Receive([]domain.Alert{a, a}, 0)
	m.Flush(0)
	m.Receive([]domain.Alert{a}, domain.Second)
	m.Flush(domain.Second) // unchanged group: no second notification
	if err := m.Deliver(domain.Second); err == nil {
		t.Fatal("expected a send failure")
	}
	// Restart before the retry: the outbox must still hold the work.
	m = newManager()
	m.Deliver(100 * domain.Second)
	m.Deliver(200 * domain.Second)
	if len(ch.Sent()) != 1 {
		t.Fatalf("sent %d", len(ch.Sent()))
	}
}

type fakeFetcher struct{ err error }

func (f fakeFetcher) Fetch(string) (string, error) { return "", f.err }

func TestPushAuthAndScrapeDown(t *testing.T) {
	q := queue.New(1)
	r := &PushReceiver{Token: "t", Queue: q, Now: func() int64 { return 1 }}
	r.Handle("wrong\nm 1")
	r.Handle("t\nm 1\ngarbage{")
	if ok, bad := r.Counts(); ok != 1 || bad != 2 || q.Lag() != 1 {
		t.Fatal(ok, bad)
	}
	if err := (Scraper{fakeFetcher{domain.ErrDown}, q}).Scrape(domain.Target{Instance: "x"}, 5); err == nil {
		t.Fatal("expected scrape error")
	}
	repo, queries := newQueries()
	q.Drain(func(s domain.LabeledSample) error { return repo.Append(s.Labels, s.Sample) })
	if v, _ := queries.Instant("up < 1", 5); len(v) != 1 {
		t.Fatal("up=0 not recorded")
	}
}
