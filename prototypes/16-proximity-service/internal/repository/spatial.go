package repository

import (
	"fmt"

	"prototypes/16-proximity-service/internal/btree"
	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/geohash"
	"prototypes/16-proximity-service/internal/quadtree"
)

// SpatialIndex answers "what is within r metres?". The chapter's four options
// are four implementations of it, so they can be swapped and compared. Within
// also reports how many rows had to be examined. Implementations are not safe
// for concurrent writes; the service layer guards them.
type SpatialIndex interface {
	Put(id int, p domain.Point)
	Remove(id int)
	Location(id int) (domain.Point, bool)
	Within(c domain.Point, radiusM float64) (hits []domain.Hit, examined int)
}

// table is the raw (id -> location) data every index is built on.
type table map[int]domain.Point

func (t table) Location(id int) (domain.Point, bool) { p, ok := t[id]; return p, ok }

// keep appends the candidate if it is really inside the circle.
func (t table) keep(c domain.Point, r float64, id int, out *[]domain.Hit) {
	if d := domain.Distance(c, t[id]); d <= r {
		*out = append(*out, domain.Hit{ID: id, Meters: d})
	}
}

// ---- 1. no index at all ----

type ScanIndex struct{ table }

func NewScanIndex() *ScanIndex                  { return &ScanIndex{table{}} }
func (x *ScanIndex) Put(id int, p domain.Point) { x.table[id] = p }
func (x *ScanIndex) Remove(id int)              { delete(x.table, id) }

func (x *ScanIndex) Within(c domain.Point, r float64) (out []domain.Hit, examined int) {
	for id := range x.table {
		examined++
		x.keep(c, r, id, &out)
	}
	return out, examined
}

// ---- 2. one B+tree per column (the chapter's naive 2D search) ----

type ColumnIndex struct {
	table
	lat, lon *btree.Tree
}

func NewColumnIndex() *ColumnIndex { return &ColumnIndex{table{}, btree.New(), btree.New()} }

// col encodes a coordinate so that string order equals numeric order.
func col(v float64) string { return fmt.Sprintf("%012.7f", v+200) }

func (x *ColumnIndex) Put(id int, p domain.Point) {
	x.Remove(id)
	x.table[id] = p
	x.lat.Insert(col(p.Lat), id)
	x.lon.Insert(col(p.Lon), id)
}

func (x *ColumnIndex) Remove(id int) {
	if p, ok := x.table[id]; ok {
		delete(x.table, id)
		x.lat.Delete(col(p.Lat), id)
		x.lon.Delete(col(p.Lon), id)
	}
}

// Within range-scans both indexes and intersects. Each scan returns a whole
// planet-wide strip, so most of the work is thrown away.
func (x *ColumnIndex) Within(c domain.Point, r float64) (out []domain.Hit, examined int) {
	for _, b := range domain.BoundingBoxes(c, r) {
		inLat := map[int]bool{}
		examined += x.lat.Range(col(b.MinLat), col(b.MaxLat)+"~", func(id int) { inLat[id] = true })
		examined += x.lon.Range(col(b.MinLon), col(b.MaxLon)+"~", func(id int) {
			if inLat[id] {
				x.keep(c, r, id, &out)
			}
		})
	}
	return out, examined
}

// ---- 3. geohash column in one B+tree: the (geohash, business_id) table ----

const fullHash = 9 // store long hashes; shorter precisions are prefix scans

type GeohashIndex struct {
	table
	tree *btree.Tree
}

func NewGeohashIndex() *GeohashIndex { return &GeohashIndex{table{}, btree.New()} }

func (x *GeohashIndex) Put(id int, p domain.Point) {
	x.Remove(id)
	x.table[id] = p
	x.tree.Insert(geohash.Encode(p, fullHash), id)
}

func (x *GeohashIndex) Remove(id int) {
	if p, ok := x.table[id]; ok {
		delete(x.table, id)
		x.tree.Delete(geohash.Encode(p, fullHash), id)
	}
}

// Cell is SELECT business_id WHERE geohash LIKE 'cell%'.
func (x *GeohashIndex) Cell(cell string) (ids []int) {
	x.tree.Range(cell, cell+"~", func(id int) { ids = append(ids, id) }) // '~' sorts after base32
	return ids
}

func (x *GeohashIndex) Within(c domain.Point, r float64) (out []domain.Hit, examined int) {
	for _, cell := range geohash.Cover(c, r) {
		for _, id := range x.Cell(cell) {
			examined++
			x.keep(c, r, id, &out)
		}
	}
	return out, examined
}

// WithinOwnCellOnly is the BUGGY version that forgets the neighbours.
func (x *GeohashIndex) WithinOwnCellOnly(c domain.Point, r float64) (out []domain.Hit) {
	for _, id := range x.Cell(geohash.Encode(c, max(geohash.PrecisionFor(c, r), 1))) {
		x.keep(c, r, id, &out)
	}
	return out
}

// ---- 4. quadtree ----

type QuadtreeIndex struct {
	table
	tree *quadtree.Tree
}

func NewQuadtreeIndex() *QuadtreeIndex { return &QuadtreeIndex{table{}, quadtree.New()} }

func (x *QuadtreeIndex) Put(id int, p domain.Point) {
	x.Remove(id)
	x.table[id] = p
	x.tree.Insert(id, p)
}

func (x *QuadtreeIndex) Remove(id int) {
	if p, ok := x.table[id]; ok {
		delete(x.table, id)
		x.tree.Remove(id, p)
	}
}

func (x *QuadtreeIndex) Within(c domain.Point, r float64) (out []domain.Hit, examined int) {
	for _, b := range domain.BoundingBoxes(c, r) {
		examined += x.tree.Search(b, func(it quadtree.Item) {
			if d := domain.Distance(c, it.P); d <= r {
				out = append(out, domain.Hit{ID: it.ID, Meters: d})
			}
		})
	}
	return out, examined
}

// Nearest returns the k closest businesses with no radius at all.
func (x *QuadtreeIndex) Nearest(p domain.Point, k int) ([]domain.Hit, int) {
	return x.tree.Nearest(p, k)
}

func (x *QuadtreeIndex) Stats() quadtree.TreeStats { return x.tree.Stats() }
