// Package domain holds the entities shared by all layers.
package domain

import (
	"errors"
	"math"
)

var (
	ErrNoRoute  = errors.New("no route between those points")
	ErrNotFound = errors.New("unknown place or location")
)

// Point is a WGS84 coordinate.
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Distance is the haversine distance in metres.
func Distance(a, b Point) float64 {
	rad := math.Pi / 180
	sLat := math.Sin((b.Lat - a.Lat) * rad / 2)
	sLon := math.Sin((b.Lon - a.Lon) * rad / 2)
	h := sLat*sLat + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*sLon*sLon
	return 2 * 6371000 * math.Asin(math.Sqrt(math.Min(1, h)))
}

// NodeID packs a routing tile and a position inside it: tile<<16 | index. So
// the id alone tells which tile file to load.
type NodeID uint32

// Tile returns the routing tile that owns the node.
func (n NodeID) Tile() int { return int(n >> 16) }

// Class is the road hierarchy level.
type Class uint8

const (
	Local Class = iota
	Arterial
	Highway
)

// Speed is the free-flow speed in metres per second.
func (c Class) Speed() float64 { return [...]float64{30, 60, 100}[c] / 3.6 }

// MaxSpeed bounds every road; A* needs it to never over-estimate.
var MaxSpeed = Highway.Speed()

// Edge is one direction of a road segment. It carries the target position so a
// search can reason about the target without loading the target's tile.
type Edge struct {
	To     NodeID
	Pos    Point
	Meters float64
	Class  Class
}

// Segment identifies a directed edge for traffic purposes.
type Segment struct{ From, To NodeID }

// Place is a node together with where it is.
type Place struct {
	ID  NodeID
	Pos Point
}

// Route is a computed path.
type Route struct {
	Path    []Place
	Meters  float64
	Seconds float64 // ETA under the traffic known at planning time
	Settled int     // nodes the search finalised
}

// Sample is one GPS fix.
type Sample struct {
	Point
	TS int64 `json:"ts"` // unix seconds
}
