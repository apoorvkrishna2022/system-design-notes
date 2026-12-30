// Package service is the business logic of navigation, location ingestion,
// traffic estimation and map tiles.
package service

import (
	"strconv"
	"strings"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/routing"
)

// Navigation plans routes and re-plans them when traffic changes.
type Navigation struct {
	roads   repository.RoadRepository
	traffic repository.TrafficRepository
	active  repository.ActiveRouteRepository
}

func NewNavigation(r repository.RoadRepository, t repository.TrafficRepository, a repository.ActiveRouteRepository) *Navigation {
	return &Navigation{r, t, a}
}

// Cost is the ETA model: length / (free-flow speed * live traffic factor).
func (n *Navigation) Cost(from, to domain.NodeID, e domain.Edge) float64 {
	return e.Meters / (e.Class.Speed() * n.traffic.Factor(domain.Segment{From: from, To: to}))
}

// Landmarks is a toy geocoding table (address -> coordinate).
var Landmarks = map[string]domain.Point{
	"harbor":  {Lat: 12.83, Lon: 77.43},
	"airport": {Lat: 13.23, Lon: 77.83},
	"stadium": {Lat: 13.02, Lon: 77.60},
	"museum":  {Lat: 12.95, Lon: 77.75},
}

// Geocode accepts a landmark name or "lat,lon" and snaps it to a road.
func (n *Navigation) Geocode(q string) (domain.Place, error) {
	p, ok := Landmarks[strings.ToLower(q)]
	if !ok {
		a, b, found := strings.Cut(q, ",")
		lat, e1 := strconv.ParseFloat(a, 64)
		lon, e2 := strconv.ParseFloat(b, 64)
		if !found || e1 != nil || e2 != nil {
			return domain.Place{}, domain.ErrNotFound
		}
		p = domain.Point{Lat: lat, Lon: lon}
	}
	return n.roads.Nearest(p)
}

// Plan returns a route; if user is set the trip is tracked for rerouting.
func (n *Navigation) Plan(user string, from, to domain.Place) (domain.Route, error) {
	route, err := routing.Hierarchical(n.roads, from, to, n.Cost)
	if err == nil && user != "" {
		n.active.Put(repository.ActiveRoute{User: user, Route: route})
	}
	return route, err
}

// ETA re-prices an existing path under current traffic.
func (n *Navigation) ETA(path []domain.Place) (seconds float64, err error) {
	for i := 0; i+1 < len(path); i++ {
		edges, err := n.roads.Expand(path[i].ID, domain.Local)
		if err != nil {
			return 0, err
		}
		for _, e := range edges {
			if e.To == path[i+1].ID {
				seconds += n.Cost(path[i].ID, e.To, e)
				break
			}
		}
	}
	return seconds, nil
}

// Reroute reports what happened to one trip touching a traffic change.
type Reroute struct {
	User     string  `json:"user"`
	OldETA   float64 `json:"old_eta_s"`
	NewETA   float64 `json:"new_eta_s"`
	Switched bool    `json:"switched"`
}

// OnTraffic is called when a tile's traffic changes: only trips through that
// tile are re-evaluated, and switched if the new route saves over a minute.
func (n *Navigation) OnTraffic(tile int) (out []Reroute, err error) {
	for _, user := range n.active.Through(tile) {
		a, ok := n.active.Get(user)
		if !ok {
			continue
		}
		old, err := n.ETA(a.Route.Path)
		if err != nil {
			return out, err
		}
		p := a.Route.Path
		fresh, err := routing.Hierarchical(n.roads, p[0], p[len(p)-1], n.Cost)
		if err != nil {
			return out, err
		}
		r := Reroute{User: user, OldETA: old, NewETA: old}
		if fresh.Seconds < old-60 {
			r.NewETA, r.Switched = fresh.Seconds, true
			n.active.Put(repository.ActiveRoute{User: user, Route: fresh})
		} else {
			a.Route.Seconds = old // same road, updated ETA
			n.active.Put(a)
		}
		out = append(out, r)
	}
	return out, nil
}

// Trip returns the current route of a user.
func (n *Navigation) Trip(user string) (domain.Route, bool) {
	a, ok := n.active.Get(user)
	return a.Route, ok
}
