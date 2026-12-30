// Package domain holds the entities shared by all layers. It imports no
// other layer.
package domain

import "math"

// Loc is one position report.
type Loc struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
	TS  int64   `json:"ts"` // unix milliseconds
}

// Mile is one mile in metres.
const Mile = 1609.344

// Distance is the haversine distance in metres. The chapter accepts
// straight-line distance (rivers are ignored).
func Distance(a, b Loc) float64 {
	rad := math.Pi / 180
	sLat := math.Sin((b.Lat - a.Lat) * rad / 2)
	sLon := math.Sin((b.Lon - a.Lon) * rad / 2)
	h := sLat*sLat + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*sLon*sLon
	return 2 * 6371000 * math.Asin(math.Sqrt(math.Min(1, h)))
}

// Valid reports whether the coordinates exist.
func (l Loc) Valid() bool { return l.Lat >= -90 && l.Lat <= 90 && l.Lon >= -180 && l.Lon <= 180 }

// Event is what a connected phone receives.
type Event struct {
	Type   string  `json:"type"` // friend, friend_gone, stranger, reconnect
	User   string  `json:"user,omitempty"`
	Meters float64 `json:"meters,omitempty"`
	Loc    *Loc    `json:"loc,omitempty"`
}

// Message is one publication on a pub/sub channel.
type Message struct {
	Channel string
	User    string
	Loc     Loc
}
