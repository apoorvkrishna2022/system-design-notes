package edge

import (
	"sync"
	"time"
)

// DataCenter is a full copy of the stack in one region; Stack is whatever
// accepts its traffic (a load balancer here).
type DataCenter[S any] struct {
	Name  string
	Stack S
	down  bool
}

// GeoDNS answers "which data center should this region use?". Clients cache
// the answer for ttl, so failover is not instant: that is why DNS TTLs for
// failover records are kept short.
type GeoDNS[S any] struct {
	mu    sync.Mutex
	dcs   []*DataCenter[S]
	pref  map[string][]string // region -> DC names, nearest first
	ttl   time.Duration
	cache map[string]dnsAnswer[S]
}

type dnsAnswer[S any] struct {
	dc      *DataCenter[S]
	expires time.Time
}

func NewGeoDNS[S any](ttl time.Duration, pref map[string][]string, dcs ...*DataCenter[S]) *GeoDNS[S] {
	return &GeoDNS[S]{ttl: ttl, pref: pref, dcs: dcs, cache: map[string]dnsAnswer[S]{}}
}

func (g *GeoDNS[S]) SetDown(name string, down bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, dc := range g.dcs {
		if dc.Name == name {
			dc.down = down
		}
	}
}

// Resolve returns the data center a client in region connects to, using the
// cached answer while it lasts. ok is false if that data center is unreachable.
func (g *GeoDNS[S]) Resolve(region string) (dc *DataCenter[S], ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	a, hit := g.cache[region]
	if !hit || time.Now().After(a.expires) {
		a = dnsAnswer[S]{expires: time.Now().Add(g.ttl)}
		for _, name := range g.pref[region] {
			for _, d := range g.dcs {
				if a.dc == nil && d.Name == name && !d.down {
					a.dc = d
				}
			}
		}
		g.cache[region] = a
	}
	if a.dc == nil || a.dc.down {
		return nil, false
	}
	return a.dc, true
}
