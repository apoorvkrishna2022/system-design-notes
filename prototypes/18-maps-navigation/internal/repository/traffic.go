package repository

import (
	"sync"

	"prototypes/18-maps-navigation/internal/domain"
)

// TrafficRepository holds the live speed of congested segments as a fraction
// of free flow (1 = clear). Only unusual segments are stored.
type TrafficRepository interface {
	Factor(s domain.Segment) float64
	Observe(s domain.Segment, factor float64)
}

type MemoryTraffic struct {
	mu sync.RWMutex
	m  map[domain.Segment]float64
}

func NewMemoryTraffic() *MemoryTraffic { return &MemoryTraffic{m: map[domain.Segment]float64{}} }

func (t *MemoryTraffic) Factor(s domain.Segment) float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if f, ok := t.m[s]; ok {
		return f
	}
	return 1
}

// Observe blends a new measurement into the old value (exponential moving
// average), so one measurement only moves the estimate halfway: repeated slow
// reports are needed to reach the true jam speed (one very slow car is still
// enough to mark a segment as slower). The factor
// stays within [0.05, 1]: never faster than free flow, which keeps A* optimal.
func (t *MemoryTraffic) Observe(s domain.Segment, factor float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	old, ok := t.m[s]
	if !ok {
		old = 1
	}
	v := 0.5*old + 0.5*min(max(factor, 0.05), 1)
	if v > 0.95 {
		delete(t.m, s)
		return
	}
	t.m[s] = v
}
