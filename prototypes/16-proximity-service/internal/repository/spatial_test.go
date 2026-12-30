package repository

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"prototypes/16-proximity-service/internal/domain"
)

func ids(h []domain.Hit) []int {
	out := []int{}
	for _, v := range h {
		out = append(out, v.ID)
	}
	slices.Sort(out)
	return out
}

// Every index must return exactly what a full scan returns, including at the
// antimeridian, the equator/meridian crossing and at high latitude.
func TestIndexesAgreeWithFullScan(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7))
	scan, quad := NewScanIndex(), NewQuadtreeIndex()
	all := map[string]SpatialIndex{"scan": scan, "columns": NewColumnIndex(), "geohash": NewGeohashIndex(), "quadtree": quad}
	centres := []domain.Point{{Lat: 0, Lon: 0}, {Lat: 10, Lon: 179.999}, {Lat: -10, Lon: -179.999}, {Lat: 78, Lon: 20}, {Lat: 37.77, Lon: -122.41}}
	id := 0
	for _, c := range centres {
		for range 800 {
			p := domain.Point{Lat: c.Lat + r.NormFloat64()*0.05, Lon: c.Lon + r.NormFloat64()*0.2}
			if p.Lon > 180 {
				p.Lon -= 360
			} else if p.Lon < -180 {
				p.Lon += 360
			}
			id++
			for _, ix := range all {
				ix.Put(id, p)
			}
		}
	}
	for i := 1; i <= id; i += 7 {
		for _, ix := range all {
			ix.Remove(i)
		}
	}
	for _, c := range centres {
		for _, radius := range []float64{200, 2000, 20000} {
			want, _ := scan.Within(c, radius)
			for name, ix := range all {
				if got, _ := ix.Within(c, radius); !slices.Equal(ids(got), ids(want)) {
					t.Fatalf("%s at %v r=%v: got %d want %d", name, c, radius, len(got), len(want))
				}
			}
		}
		truth, _ := scan.Within(c, math.MaxFloat64)
		slices.SortFunc(truth, func(a, b domain.Hit) int {
			if a.Meters < b.Meters {
				return -1
			}
			if a.Meters > b.Meters {
				return 1
			}
			return 0
		})
		knn, _ := quad.Nearest(c, 10)
		if !slices.Equal(ids(knn), ids(truth[:10])) {
			t.Fatalf("kNN at %v differs: %v vs %v", c, knn, truth[:10])
		}
	}
}

// A circle that reaches over the pole covers every longitude.
func TestIndexesAgreeWithFullScanAtThePole(t *testing.T) {
	centre := domain.Point{Lat: 89.9995, Lon: 0}
	for name, ix := range map[string]SpatialIndex{
		"scan": NewScanIndex(), "columns": NewColumnIndex(), "geohash": NewGeohashIndex(), "quadtree": NewQuadtreeIndex(),
	} {
		ix.Put(1, domain.Point{Lat: 89.9999, Lon: 180}) // about 67 m away, across the pole
		if got, _ := ix.Within(centre, 100); len(got) != 1 {
			t.Errorf("%s: found %d, want 1", name, len(got))
		}
	}
}
