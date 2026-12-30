// Package domain holds the entities and geometry shared by every layer. It
// imports no other package of this project.
package domain

import "errors"

// ErrNotFound is returned when a business does not exist.
var ErrNotFound = errors.New("no such business")

// ErrInvalid is returned for a business without a name or with bad coordinates.
var ErrInvalid = errors.New("name and a valid location are required")

// Business is one row of the business table.
type Business struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Loc      Point  `json:"location"`
}

// Change is one entry of the replication log.
type Change struct {
	Business Business
	Deleted  bool
}

// Hit is a search candidate and its distance from the query point.
type Hit struct {
	ID     int
	Meters float64
}

// Valid reports whether p is a real coordinate.
func (p Point) Valid() bool { return p.Lat >= -90 && p.Lat <= 90 && p.Lon >= -180 && p.Lon <= 180 }
