package tile

import (
	"strings"
	"testing"

	"prototypes/18-maps-navigation/internal/domain"
)

func TestTileContainsPointAndQuadkeyNests(t *testing.T) {
	p := domain.Point{Lat: 13.02, Lon: 77.6}
	parent := At(p, 5).Quadkey()
	for z := 6; z <= 18; z++ {
		tl := At(p, z)
		sw, ne := tl.Bounds()
		if p.Lat < sw.Lat || p.Lat > ne.Lat || p.Lon < sw.Lon || p.Lon > ne.Lon {
			t.Fatal("outside", z)
		}
		if !strings.HasPrefix(tl.Quadkey(), parent) {
			t.Fatal("child key must extend the parent's")
		}
		parent = tl.Quadkey()
	}
	if got := (Tile{Z: 3, X: 3, Y: 5}).Quadkey(); got != "213" { // documented example
		t.Fatal(got)
	}
}
