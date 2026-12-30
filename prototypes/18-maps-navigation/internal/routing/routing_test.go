package routing_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/roadgen"
	"prototypes/18-maps-navigation/internal/routing"
)

func free(_, _ domain.NodeID, e domain.Edge) float64 { return e.Meters / e.Class.Speed() }

// A* must equal Dijkstra; every algorithm must return a path that really
// exists, whose cost adds up, from the in-memory graph and from tiles.
func TestAlgorithms(t *testing.T) {
	net := roadgen.Generate(7)
	dir := t.TempDir()
	if _, _, err := repository.WriteTiles(net, dir); err != nil {
		t.Fatal(err)
	}
	graphs := []routing.Graph{repository.NewMemoryRoads(net), repository.OpenTiledRoads(net, dir, 64)}
	r := rand.New(rand.NewPCG(1, 2))
	for range 6 {
		from, to := net.At(r.IntN(roadgen.Side), r.IntN(roadgen.Side)), net.At(r.IntN(roadgen.Side), r.IntN(roadgen.Side))
		for _, g := range graphs {
			best, err := routing.Dijkstra(g, from, to, free)
			if err != nil {
				t.Fatal(err)
			}
			for name, f := range map[string]func(routing.Graph, domain.Place, domain.Place, routing.Cost) (domain.Route, error){
				"astar": routing.AStar, "hierarchical": routing.Hierarchical,
			} {
				got, err := f(g, from, to, free)
				if err != nil {
					t.Fatal(name, err)
				}
				sum := 0.0
				for i := 0; i+1 < len(got.Path); i++ {
					edges, _ := g.Expand(got.Path[i].ID, domain.Local)
					ok := false
					for _, e := range edges {
						if e.To == got.Path[i+1].ID {
							sum, ok = sum+free(0, 0, e), true
							break
						}
					}
					if !ok {
						t.Fatal(name, "path uses a road that does not exist")
					}
				}
				if got.Path[0].ID != from.ID || got.Path[len(got.Path)-1].ID != to.ID || math.Abs(sum-got.Seconds) > 0.5 {
					t.Fatal(name, "bad path", sum, got.Seconds)
				}
				if got.Seconds < best.Seconds-0.5 || (name == "astar" && got.Seconds > best.Seconds+0.5) ||
					got.Seconds > best.Seconds*1.2 {
					t.Fatal(name, got.Seconds, "optimal", best.Seconds)
				}
			}
		}
	}
}
