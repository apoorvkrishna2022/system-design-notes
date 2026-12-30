package service

import (
	"testing"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/roadgen"
)

// A trip that stays on its road must still report the new, slower ETA.
func TestTripETAUpdatesWhenNotRerouted(t *testing.T) {
	net := roadgen.Generate(42)
	traffic := repository.NewMemoryTraffic()
	nav := NewNavigation(repository.NewMemoryRoads(net), traffic, repository.NewIndexedRoutes())
	route, err := nav.Plan("u", net.At(10, 10), net.At(10, 14))
	if err != nil {
		t.Fatal(err)
	}
	traffic.Observe(domain.Segment{From: route.Path[0].ID, To: route.Path[1].ID}, 0.5)
	res, err := nav.OnTraffic(route.Path[0].ID.Tile())
	if err != nil || len(res) != 1 || res[0].Switched {
		t.Fatalf("want one unswitched trip, got %+v %v", res, err)
	}
	if got, _ := nav.Trip("u"); got.Seconds != res[0].NewETA || got.Seconds <= route.Seconds {
		t.Fatalf("trip ETA %.1f, reported %.1f, planned %.1f", got.Seconds, res[0].NewETA, route.Seconds)
	}
}
