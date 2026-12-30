package repository

import (
	"sync"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/ratelimit"
)

// Memory keeps one limiter per key in this process. With N gateways a client
// effectively gets N times the limit.
// (It never evicts idle keys; a real one must, or memory grows without bound.)
type Memory struct {
	mu   sync.Mutex
	keys map[string]memoryEntry
}

type memoryEntry struct {
	limiter ratelimit.Limiter
	spec    domain.Spec
}

func NewMemory() *Memory { return &Memory{keys: map[string]memoryEntry{}} }

func (m *Memory) Take(key string, spec domain.Spec) (domain.Decision, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.keys[key]
	if e.limiter == nil || e.spec != spec { // new key, or the rule was reloaded
		l, err := ratelimit.New(spec)
		if err != nil {
			return domain.Decision{}, err
		}
		e = memoryEntry{l, spec}
		m.keys[key] = e
	}
	return e.limiter.Allow(time.Now()), nil
}
