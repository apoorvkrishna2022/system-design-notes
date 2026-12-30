// Package tile is Web Mercator tile addressing. At zoom z the world is a
// 2^z by 2^z grid of 256px squares, so a tile is named by (z, x, y) and any
// client can compute the names it needs without asking the server.
package tile

import (
	"math"

	"prototypes/18-maps-navigation/internal/domain"
)

// Tile is one map image address.
type Tile struct{ Z, X, Y int }

// At returns the tile containing p. Mercator stretches latitude with
// ln(tan + sec) so that angles (street corners) keep their shape.
func At(p domain.Point, z int) Tile {
	n := math.Exp2(float64(z))
	lat := math.Max(-85.05112878, math.Min(85.05112878, p.Lat)) * math.Pi / 180
	x := (p.Lon + 180) / 360 * n
	y := (1 - math.Log(math.Tan(lat)+1/math.Cos(lat))/math.Pi) / 2 * n
	clamp := func(v float64) int { return int(math.Max(0, math.Min(n-1, math.Floor(v)))) }
	return Tile{z, clamp(x), clamp(y)}
}

// Corner returns the north-west corner of a tile.
func Corner(z, x, y int) domain.Point {
	n := math.Exp2(float64(z))
	lat := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(y)/n)))
	return domain.Point{Lat: lat * 180 / math.Pi, Lon: float64(x)/n*360 - 180}
}

// Bounds returns the south-west and north-east corners.
func (t Tile) Bounds() (sw, ne domain.Point) {
	nw, se := Corner(t.Z, t.X, t.Y), Corner(t.Z, t.X+1, t.Y+1)
	return domain.Point{Lat: se.Lat, Lon: nw.Lon}, domain.Point{Lat: nw.Lat, Lon: se.Lon}
}

// Quadkey is the one-string form: one digit (0-3) per zoom level, so a child's
// key starts with its parent's, much like a geohash.
func (t Tile) Quadkey() string {
	k := make([]byte, t.Z)
	for i := range k {
		bit := t.Z - 1 - i
		k[i] = byte('0' + (t.X>>bit)&1 + 2*((t.Y>>bit)&1))
	}
	return string(k)
}

// Viewport lists the tiles a screen of w x h pixels centred on p needs.
func Viewport(p domain.Point, z, w, h int) []Tile {
	c := At(p, z)
	var out []Tile
	for dy := -(h / 512) - 1; dy <= h/512+1; dy++ {
		for dx := -(w / 512) - 1; dx <= w/512+1; dx++ {
			if x, y := c.X+dx, c.Y+dy; x >= 0 && y >= 0 && x < 1<<z && y < 1<<z {
				out = append(out, Tile{z, x, y})
			}
		}
	}
	return out
}
