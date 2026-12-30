package domain

import "math"

// Point is a WGS84 coordinate in degrees.
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Box is an axis-aligned lat/lon rectangle.
type Box struct{ MinLat, MaxLat, MinLon, MaxLon float64 }

const (
	earthRadiusM = 6371000.0
	MetersPerDeg = earthRadiusM * math.Pi / 180 // length of one degree of latitude
)

// Distance is the haversine great-circle distance in metres.
func Distance(a, b Point) float64 {
	rad := math.Pi / 180
	dLat := (b.Lat - a.Lat) * rad
	dLon := (b.Lon - a.Lon) * rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusM * math.Asin(math.Sqrt(math.Min(1, h)))
}

// when the circle crosses the antimeridian (+180/-180), because longitude
// wraps around but index keys do not.
// BoundingBoxes returns the rectangle(s) enclosing a circle. There are two
func BoundingBoxes(c Point, radiusM float64) []Box {
	dLat := radiusM / MetersPerDeg
	minLat, maxLat := math.Max(c.Lat-dLat, -90), math.Min(c.Lat+dLat, 90)

	// A degree of longitude shrinks with cos(latitude). Use the latitude in
	// the circle that is closest to a pole so the box is never too narrow.
	// A circle that reaches (almost) to a pole spans every longitude.
	worst := math.Max(math.Abs(minLat), math.Abs(maxLat))
	dLon := dLat / math.Cos(worst*math.Pi/180)
	if worst >= 89.9 || dLon >= 180 {
		return []Box{{minLat, maxLat, -180, 180}}
	}
	lo, hi := c.Lon-dLon, c.Lon+dLon
	switch {
	case lo < -180:
		return []Box{{minLat, maxLat, -180, hi}, {minLat, maxLat, lo + 360, 180}}
	case hi > 180:
		return []Box{{minLat, maxLat, lo, 180}, {minLat, maxLat, -180, hi - 360}}
	}
	return []Box{{minLat, maxLat, lo, hi}}
}

func (b Box) Contains(p Point) bool {
	return p.Lat >= b.MinLat && p.Lat <= b.MaxLat && p.Lon >= b.MinLon && p.Lon <= b.MaxLon
}

func (b Box) Intersects(o Box) bool {
	return b.MinLat <= o.MaxLat && b.MaxLat >= o.MinLat && b.MinLon <= o.MaxLon && b.MaxLon >= o.MinLon
}
