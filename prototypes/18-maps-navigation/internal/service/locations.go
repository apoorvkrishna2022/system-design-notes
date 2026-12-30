package service

import (
	"errors"
	"slices"
	"sync"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/stream"
)

// Report is what flows through the location stream.
type Report struct {
	User    string
	Samples []domain.Sample
}

// Locations ingests batches: store them, then publish for other consumers.
type Locations struct {
	repo repository.LocationRepository
	log  *stream.Log[Report]
}

func NewLocations(r repository.LocationRepository, l *stream.Log[Report]) *Locations {
	return &Locations{r, l}
}

var ErrBadBatch = errors.New("batch needs a user and 1..3600 samples")

// Ingest returns how many samples were new (retries add nothing).
func (s *Locations) Ingest(user string, batch []domain.Sample) (int, error) {
	if user == "" || len(batch) == 0 || len(batch) > 3600 {
		return 0, ErrBadBatch
	}
	added, err := s.repo.Append(user, batch)
	if err == nil && len(added) > 0 {
		s.log.Append(Report{user, added})
	}
	return len(added), err
}

// TrafficEstimator consumes the stream and turns probe movements into speeds.
type TrafficEstimator struct {
	mu      sync.Mutex
	roads   repository.RoadRepository
	traffic repository.TrafficRepository
	log     *stream.Log[Report]
	last    map[string]visit
}

type visit struct {
	node domain.NodeID
	ts   int64
}

func NewTrafficEstimator(r repository.RoadRepository, t repository.TrafficRepository, l *stream.Log[Report]) *TrafficEstimator {
	return &TrafficEstimator{roads: r, traffic: t, log: l, last: map[string]visit{}}
}

// Process handles new reports and returns the tiles whose traffic changed.
// "Map matching" is simplified: a fix is snapped to the nearest intersection,
// and the time between two adjacent intersections gives the segment speed.
func (t *TrafficEstimator) Process() (changed []int, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, rep := range t.log.Poll("traffic") {
		for _, s := range rep.Samples {
			at, err := t.roads.Nearest(s.Point)
			if err != nil {
				continue // off the map
			}
			prev, ok := t.last[rep.User]
			if ok && prev.node == at.ID {
				continue
			}
			t.last[rep.User] = visit{at.ID, s.TS}
			if !ok || s.TS <= prev.ts {
				continue
			}
			edges, err := t.roads.Expand(prev.node, domain.Local)
			if err != nil {
				return changed, err
			}
			for _, e := range edges {
				if e.To != at.ID {
					continue
				}
				seg := domain.Segment{From: prev.node, To: at.ID}
				before := t.traffic.Factor(seg)
				t.traffic.Observe(seg, e.Meters/float64(s.TS-prev.ts)/e.Class.Speed())
				if before-t.traffic.Factor(seg) > 0.2 && !slices.Contains(changed, prev.node.Tile()) {
					changed = append(changed, prev.node.Tile())
				}
			}
		}
	}
	return changed, nil
}
