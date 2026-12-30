package service

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/repository"
)

// Manager turns a noisy stream of alerts into few notifications:
//   - DEDUPLICATE: the same alert from repeated evaluations, or from two
//     redundant rule servers, is one alert.
//   - GROUP: fifty hosts failing for one reason make one message.
//   - SILENCE: planned maintenance stays quiet.
//   - DELIVER AT LEAST ONCE: notifications are written to a durable outbox
//     before sending and retried with exponential backoff until acknowledged.

// Channel is an external service: email, pager, webhook.
type Channel interface {
	Name() string
	Send(n domain.Notification) error
}

type alertGroup struct {
	alerts     map[string]domain.Alert
	firstSeen  int64
	lastSent   string // the membership last notified
	lastSentAt int64
}

type Manager struct {
	mu                        sync.Mutex
	GroupBy                   []string
	GroupWait, RepeatInterval int64
	Routes                    map[string]string // severity -> channel name
	store                     repository.OutboxRepository
	outbox                    []domain.Notification
	channels                  map[string]Channel
	groups                    map[string]*alertGroup
	silences                  []domain.Silence
}

// NewManager reloads unfinished work from the store.
func NewManager(store repository.OutboxRepository, channels ...Channel) (*Manager, error) {
	m := &Manager{GroupBy: []string{"alertname"}, GroupWait: 30 * domain.Second, RepeatInterval: 4 * domain.Hour,
		Routes: map[string]string{}, store: store, channels: map[string]Channel{}, groups: map[string]*alertGroup{}}
	for _, c := range channels {
		m.channels[c.Name()] = c
	}
	var err error
	m.outbox, err = store.Load()
	return m, err
}

func (m *Manager) Silence(s domain.Silence) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.silences = append(m.silences, s)
}

func (m *Manager) silenced(l domain.Labels, now int64) bool {
	return slices.ContainsFunc(m.silences, func(s domain.Silence) bool {
		return now < s.Until && !slices.ContainsFunc(s.Matchers, func(x domain.Matcher) bool { return !x.Matches(l) })
	})
}

// Receive takes alerts from rule evaluators. The fingerprint is the label set,
// so a repeat simply overwrites the entry: that is the deduplication.
func (m *Manager) Receive(alerts []domain.Alert, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range alerts {
		l := domain.Labels{}
		for _, k := range m.GroupBy {
			l[k] = a.Labels[k]
		}
		key := l.String()
		g := m.groups[key]
		if g == nil {
			if a.State == domain.Resolved {
				continue
			}
			g = &alertGroup{alerts: map[string]domain.Alert{}, firstSeen: now}
			m.groups[key] = g
		}
		g.alerts[a.Labels.String()] = a
	}
}

// Flush writes due notifications to the outbox.
func (m *Manager) Flush(now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, key := range slices.Sorted(maps.Keys(m.groups)) {
		g := m.groups[key]
		if now-g.firstSeen < m.GroupWait {
			continue // wait a moment so related alerts travel together
		}
		var firing, resolved []string
		severity := ""
		for _, fp := range slices.Sorted(maps.Keys(g.alerts)) {
			a := g.alerts[fp]
			if m.silenced(a.Labels, now) {
				continue
			}
			severity = a.Labels["severity"]
			who := a.Labels["instance"]
			if who == "" {
				who = a.Labels.String()
			}
			if a.State == domain.Resolved {
				resolved = append(resolved, who)
			} else {
				firing = append(firing, who)
			}
		}
		state := strings.Join(firing, ",") + "|" + strings.Join(resolved, ",")
		unchanged := state == g.lastSent && now-g.lastSentAt < m.RepeatInterval
		if state == "|" || unchanged {
			continue
		}
		g.lastSent, g.lastSentAt = state, now
		text := fmt.Sprintf("FIRING %s: %s", key, strings.Join(firing, ", "))
		if len(firing) == 0 {
			text = fmt.Sprintf("RESOLVED %s: %s", key, strings.Join(resolved, ", "))
		}
		m.outbox = append(m.outbox, domain.Notification{ID: fmt.Sprintf("n%d", len(m.outbox)+1),
			Channel: m.Routes[severity], Text: text, NextTry: now})
		maps.DeleteFunc(g.alerts, func(_ string, a domain.Alert) bool { return a.State == domain.Resolved })
		// Remember what is still firing, so that dropping the resolved alerts
		// does not look like another change on the next flush.
		g.lastSent = strings.Join(firing, ",") + "|"
		if len(g.alerts) == 0 {
			delete(m.groups, key)
		}
	}
	return m.store.Save(m.outbox)
}

// Deliver attempts every due notification.
func (m *Manager) Deliver(now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var errs []error
	for i := range m.outbox {
		n := &m.outbox[i]
		if n.Done || now < n.NextTry {
			continue
		}
		c := m.channels[n.Channel]
		if c == nil {
			errs = append(errs, fmt.Errorf("no channel %q for %s", n.Channel, n.ID))
			continue
		}
		n.Attempts++
		if err := c.Send(*n); err != nil {
			// 2s, 4s, 8s ... capped, so a struggling service can recover.
			n.NextTry = now + min(domain.Second<<min(n.Attempts, 20), 5*domain.Minute)
			errs = append(errs, err)
			continue
		}
		n.Done = true // a crash right here means one repeat: at-least-once
	}
	return errors.Join(append(errs, m.store.Save(m.outbox))...)
}
