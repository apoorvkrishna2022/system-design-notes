// Package service holds the monitoring logic: collect, ingest, query, alert,
// notify. It depends on repository interfaces only.
package service

import (
	"crypto/subtle"
	"strings"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/exposition"
	"prototypes/20-metrics-monitoring/internal/queue"
)

// Fetcher gets a target's /metrics page (HTTP in the transport layer).
type Fetcher interface {
	Fetch(url string) (string, error)
}

// Scraper is the PULL collector.
type Scraper struct {
	Fetcher Fetcher
	Queue   *queue.Queue
}

// Scrape pulls one target and publishes its metrics. It always records `up`,
// so "the target is dead" is itself a metric that can raise an alert.
func (s Scraper) Scrape(t domain.Target, now int64) error {
	publish := func(l domain.Labels, v float64) {
		l["instance"] = t.Instance
		for k, val := range t.Labels {
			l[k] = val
		}
		s.Queue.Publish(domain.LabeledSample{Labels: l, Sample: domain.Sample{T: now, V: v}})
	}
	body, err := s.Fetcher.Fetch(t.URL)
	up := 1.0
	if err != nil {
		up = 0
	}
	publish(domain.Labels{domain.NameLabel: "up"}, up)
	for _, line := range strings.Split(body, "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		if l, v, perr := exposition.ParseLine(line); perr == nil {
			publish(l, v)
		}
	}
	return err
}

// PushReceiver is the PUSH collector's logic. Anyone can send a packet, so
// each one must carry a token (the chapter's allow-list).
type PushReceiver struct {
	Token string
	Queue *queue.Queue
	Now   func() int64

	mu            sync.Mutex
	accepted, bad int
}

// Handle accepts a packet: first line the token, then metric lines.
func (r *PushReceiver) Handle(packet string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lines := strings.Split(strings.TrimSpace(packet), "\n")
	// Constant-time comparison, so timing does not leak the token.
	if subtle.ConstantTimeCompare([]byte(lines[0]), []byte(r.Token)) != 1 {
		r.bad++
		return
	}
	for _, line := range lines[1:] {
		if l, v, err := exposition.ParseLine(line); err == nil {
			r.Queue.Publish(domain.LabeledSample{Labels: l, Sample: domain.Sample{T: r.Now(), V: v}})
			r.accepted++
		} else {
			r.bad++
		}
	}
}

func (r *PushReceiver) Counts() (accepted, rejected int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.accepted, r.bad
}

// Agent runs next to the application. It sums events locally and sends one
// line per series instead of one packet per event.
type Agent struct {
	Token  string
	Send   func(packet []byte) error
	counts map[string]float64
}

func (a *Agent) Inc(series string) {
	if a.counts == nil {
		a.counts = map[string]float64{}
	}
	a.counts[series]++
}

func (a *Agent) Flush() (lines int, err error) {
	lines = len(a.counts)
	err = a.Send([]byte(a.Token + "\n" + exposition.Format(a.counts)))
	clear(a.counts)
	return lines, err
}
