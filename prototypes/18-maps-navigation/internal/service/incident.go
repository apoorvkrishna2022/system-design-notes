package service

import (
	"prototypes/18-maps-navigation/internal/domain"
)

// ReportIncident slows every road starting within radius metres of p (an
// operator or partner feed, as opposed to speeds inferred from phones) and
// re-plans the trips that pass through the affected routing tiles.
func (n *Navigation) ReportIncident(p domain.Point, radius, factor float64) ([]Reroute, error) {
	centre, err := n.roads.Nearest(p)
	if err != nil {
		return nil, err
	}
	seen := map[domain.NodeID]bool{centre.ID: true}
	queue := []domain.Place{centre}
	tiles := map[int]bool{}
	for len(queue) > 0 { // breadth-first walk of the roads inside the circle
		at := queue[0]
		queue = queue[1:]
		edges, err := n.roads.Expand(at.ID, domain.Local)
		if err != nil {
			return nil, err
		}
		for _, e := range edges {
			if domain.Distance(centre.Pos, e.Pos) > radius {
				continue
			}
			for _, seg := range []domain.Segment{{From: at.ID, To: e.To}, {From: e.To, To: at.ID}} {
				for range 4 { // repeated reports converge the moving average
					n.traffic.Observe(seg, factor)
				}
			}
			tiles[at.ID.Tile()] = true
			if !seen[e.To] {
				seen[e.To] = true
				queue = append(queue, domain.Place{ID: e.To, Pos: e.Pos})
			}
		}
	}
	done := map[string]bool{}
	out := []Reroute{}
	for t := range tiles {
		rs, err := n.OnTraffic(t)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			if !done[r.User] {
				done[r.User] = true
				out = append(out, r)
			}
		}
	}
	return out, nil
}
