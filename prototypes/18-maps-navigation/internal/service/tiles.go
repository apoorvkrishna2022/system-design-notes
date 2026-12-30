package service

import (
	"fmt"
	"strings"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/lru"
	"prototypes/18-maps-navigation/internal/roadgen"
	"prototypes/18-maps-navigation/internal/tile"
)

// Tiles renders vector map tiles (SVG) and caches them the way a CDN would.
type Tiles struct {
	net   *roadgen.Network
	cache *lru.Cache[tile.Tile, []byte]
}

func NewTiles(n *roadgen.Network) *Tiles {
	return &Tiles{n, lru.New[tile.Tile, []byte](500)}
}

// detail is the level of detail: zoomed out, side streets are not drawn.
func detail(z int) domain.Class {
	switch {
	case z >= 14:
		return domain.Local
	case z >= 12:
		return domain.Arterial
	}
	return domain.Highway
}

// Render returns the tile and whether the cache already had it.
func (s *Tiles) Render(t tile.Tile) (svg []byte, hit bool) {
	if b, ok := s.cache.Get(t); ok {
		return b, true
	}
	sw, ne := t.Bounds()
	nw, se := tile.Corner(t.Z, t.X, t.Y), tile.Corner(t.Z, t.X+1, t.Y+1)
	px := func(p domain.Point) (float64, float64) { // linear inside one small tile
		return (p.Lon - nw.Lon) / (se.Lon - nw.Lon) * 256, (nw.Lat - p.Lat) / (nw.Lat - se.Lat) * 256
	}
	var paths [3]strings.Builder
	const m = 2 * roadgen.Step // margin so roads crossing the edge are drawn
	row0 := max(0, int((sw.Lat-m-roadgen.OriginLat)/roadgen.Step))
	row1 := min(roadgen.Side-1, int((ne.Lat+m-roadgen.OriginLat)/roadgen.Step))
	col0 := max(0, int((sw.Lon-m-roadgen.OriginLon)/roadgen.Step))
	col1 := min(roadgen.Side-1, int((ne.Lon+m-roadgen.OriginLon)/roadgen.Step))
	for r := row0; r <= row1; r++ {
		for c := col0; c <= col1; c++ {
			from := s.net.At(r, c)
			for _, e := range s.net.Edges[from.ID] {
				if e.Class >= detail(t.Z) && from.ID < e.To { // draw each road once
					x1, y1 := px(from.Pos)
					x2, y2 := px(e.Pos)
					fmt.Fprintf(&paths[e.Class], "M%.0f %.0fL%.0f %.0f", x1, y1, x2, y2)
				}
			}
		}
	}
	var out strings.Builder
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256" fill="none">`)
	for c, style := range [3]string{`stroke="#bbb" stroke-width="1"`, `stroke="#888" stroke-width="2"`, `stroke="#e8a33d" stroke-width="3"`} {
		if paths[c].Len() > 0 {
			fmt.Fprintf(&out, `<path %s d="%s"/>`, style, paths[c].String())
		}
	}
	out.WriteString(`</svg>`)
	b := []byte(out.String())
	s.cache.Put(t, b)
	return b, false
}
