// Package repository holds storage: interfaces and their implementations.
package repository

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"

	"prototypes/18-maps-navigation/internal/binenc"
	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/lru"
	"prototypes/18-maps-navigation/internal/roadgen"
)

// RoadRepository is the road network. Expand returns edges of class >= min.
type RoadRepository interface {
	Expand(id domain.NodeID, min domain.Class) ([]domain.Edge, error)
	Nearest(p domain.Point) (domain.Place, error)
}

// ---- implementation 1: the whole world in RAM (does not scale) ----

type MemoryRoads struct{ net *roadgen.Network }

func NewMemoryRoads(n *roadgen.Network) *MemoryRoads { return &MemoryRoads{n} }

func (m *MemoryRoads) Expand(id domain.NodeID, min domain.Class) ([]domain.Edge, error) {
	all := m.net.Edges[id]
	if min == domain.Local {
		return all, nil
	}
	var out []domain.Edge
	for _, e := range all {
		if e.Class >= min {
			out = append(out, e)
		}
	}
	return out, nil
}

func (m *MemoryRoads) Nearest(p domain.Point) (domain.Place, error) {
	row := int(math.Round((p.Lat - roadgen.OriginLat) / roadgen.Step))
	col := int(math.Round((p.Lon - roadgen.OriginLon) / roadgen.Step))
	if row < 0 || col < 0 || row >= roadgen.Side || col >= roadgen.Side {
		return domain.Place{}, domain.ErrNotFound
	}
	return m.net.At(row, col), nil
}

// ---- implementation 2: routing tiles in object storage, cached ----

// TiledRoads stands for routing tiles in S3 with an aggressive cache. There is
// one file per (level, tile): level 0 holds all roads in small tiles; level 1
// only arterials and highways in tiles 4x wider; level 2 only highways, 16x
// wider. Long routes therefore load little data.
type TiledRoads struct {
	*MemoryRoads // used only for Nearest (the geocoding index)
	dir          string
	cache        *lru.Cache[tileKey, map[domain.NodeID][]domain.Edge]

	mu          sync.Mutex
	Loads       [3]int // files read per level
	BytesLoaded int
}

type tileKey struct {
	level    domain.Class
	row, col int
}

func (k tileKey) file() string { return fmt.Sprintf("L%d_%d_%d.tile", k.level, k.row, k.col) }

func keyFor(id domain.NodeID, level domain.Class) tileKey {
	t, shrink := id.Tile(), 2*int(level)
	return tileKey{level, (t / roadgen.TilesSide) >> shrink, (t % roadgen.TilesSide) >> shrink}
}

// WriteTiles is the offline pipeline: split the network into tile files and
// return their total size.
func WriteTiles(n *roadgen.Network, dir string) (files, bytes int, err error) {
	tiles := map[tileKey]map[domain.NodeID][]domain.Edge{}
	for id, edges := range n.Edges {
		for level := domain.Local; level <= domain.Highway; level++ {
			for _, e := range edges {
				if e.Class < level {
					continue
				}
				k := keyFor(id, level)
				if tiles[k] == nil {
					tiles[k] = map[domain.NodeID][]domain.Edge{}
				}
				tiles[k][id] = append(tiles[k][id], e)
			}
		}
	}
	for k, t := range tiles {
		b := encodeTile(t)
		if err := os.WriteFile(filepath.Join(dir, k.file()), b, 0o600); err != nil {
			return 0, 0, err
		}
		bytes += len(b)
	}
	return len(tiles), bytes, nil
}

const fixed = 1e7 // coordinates as integers, ~1 cm resolution

// encodeTile writes the adjacency list with delta + varint coding.
func encodeTile(t map[domain.NodeID][]domain.Edge) []byte {
	b := binenc.AppendUvarint(nil, uint64(len(t)))
	var prevID, prevLat, prevLon int64
	for id, edges := range t {
		b = binenc.AppendVarint(b, int64(id)-prevID)
		b = binenc.AppendUvarint(b, uint64(len(edges)))
		prevID = int64(id)
		for _, e := range edges {
			lat, lon := int64(math.Round(e.Pos.Lat*fixed)), int64(math.Round(e.Pos.Lon*fixed))
			b = binenc.AppendVarint(b, int64(e.To)-int64(id))
			b = binenc.AppendVarint(b, lat-prevLat)
			b = binenc.AppendVarint(b, lon-prevLon)
			b = binenc.AppendUvarint(b, uint64(math.Round(e.Meters*10))) // decimetres
			b = append(b, byte(e.Class))
			prevLat, prevLon = lat, lon
		}
	}
	return b
}

func decodeTile(data []byte) (map[domain.NodeID][]domain.Edge, error) {
	r := &binenc.Reader{B: data}
	out := map[domain.NodeID][]domain.Edge{}
	var id, lat, lon int64
	for n := r.Uvarint(); n > 0 && r.Err == nil; n-- {
		id += r.Varint()
		for c := r.Uvarint(); c > 0 && r.Err == nil; c-- {
			to := id + r.Varint()
			lat += r.Varint()
			lon += r.Varint()
			meters := float64(r.Uvarint()) / 10
			class := domain.Class(r.Uvarint())
			out[domain.NodeID(id)] = append(out[domain.NodeID(id)], domain.Edge{
				To: domain.NodeID(to), Meters: meters, Class: class,
				Pos: domain.Point{Lat: float64(lat) / fixed, Lon: float64(lon) / fixed},
			})
		}
	}
	return out, r.Err
}

// OpenTiledRoads serves tiles previously written to dir.
func OpenTiledRoads(n *roadgen.Network, dir string, cacheTiles int) *TiledRoads {
	return &TiledRoads{MemoryRoads: NewMemoryRoads(n), dir: dir,
		cache: lru.New[tileKey, map[domain.NodeID][]domain.Edge](cacheTiles)}
}

func (t *TiledRoads) Expand(id domain.NodeID, min domain.Class) ([]domain.Edge, error) {
	k := keyFor(id, min)
	tile, ok := t.cache.Get(k)
	if !ok {
		data, err := os.ReadFile(filepath.Join(t.dir, k.file()))
		if os.IsNotExist(err) {
			data = []byte{0} // no road of this level in that area
		} else if err != nil {
			return nil, err
		}
		if tile, err = decodeTile(data); err != nil {
			return nil, fmt.Errorf("%s: %w", k.file(), err)
		}
		t.cache.Put(k, tile)
		t.mu.Lock()
		t.Loads[min]++
		t.BytesLoaded += len(data)
		t.mu.Unlock()
	}
	return tile[id], nil
}

// Usage reports how many tile files and bytes were fetched from storage.
func (t *TiledRoads) Usage() (loads [3]int, bytes int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Loads, t.BytesLoaded
}
