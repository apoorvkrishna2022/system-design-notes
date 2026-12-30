package service

import (
	"strings"

	"prototypes/04-rate-limiter/internal/domain"
)

// Admit applies the two limiters that count requests IN PROGRESS rather than
// requests per second: a per-client concurrency cap, and a load shedder that
// reserves capacity for critical endpoints (Stripe describes both kinds).
// The caller must call release when the request finishes.
func (l *Limiter) Admit(path string, id Identity) (release func(), err error) {
	cfg := l.Rules.Config()
	client := id.key("api_key")
	l.mu.Lock()
	defer l.mu.Unlock()
	if cfg.MaxConcurrentPerClient > 0 && l.inFlight[client] >= cfg.MaxConcurrentPerClient {
		l.Stats.TooConcurrent.Add(1)
		return nil, domain.ErrTooConcurrent
	}
	room := cfg.Capacity
	if !strings.HasPrefix(path, "/v1/charges") { // not critical
		room = int(float64(cfg.Capacity) * (1 - cfg.ReservedForCritical))
	}
	if cfg.Capacity > 0 && l.total >= room {
		l.Stats.Shed.Add(1)
		return nil, domain.ErrOverloaded
	}
	l.inFlight[client]++
	l.total++
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.total--
		if l.inFlight[client]--; l.inFlight[client] == 0 {
			delete(l.inFlight, client)
		}
	}, nil
}
