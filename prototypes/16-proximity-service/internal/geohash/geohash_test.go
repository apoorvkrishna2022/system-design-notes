package geohash

import (
	"testing"

	"prototypes/16-proximity-service/internal/domain"
)

func TestKnownValueAndNeighbours(t *testing.T) {
	p := domain.Point{Lat: 52.205, Lon: 0.119}
	if got := Encode(p, 7); got != "u120fxw" { // example from movable-type's geohash page
		t.Fatal(got)
	}
	if !Bounds("u120fxw").Contains(p) {
		t.Fatal("bounds do not contain the point")
	}
	if n := Neighbors("u120fx"); len(n) != 9 {
		t.Fatal(n)
	}
}
