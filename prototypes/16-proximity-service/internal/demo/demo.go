// Package demo narrates the chapter using the real repositories and services.
package demo

import (
	"fmt"
	"io"
	"math/rand/v2"
	"time"

	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/geohash"
	"prototypes/16-proximity-service/internal/lru"
	"prototypes/16-proximity-service/internal/quadtree"
	"prototypes/16-proximity-service/internal/repository"
	"prototypes/16-proximity-service/internal/service"
)

func section(w io.Writer, title string) { fmt.Fprintf(w, "\n=== %s ===\n", title) }

// Run narrates the chapter using n generated businesses.
func Run(w io.Writer, n int) {
	repo := repository.NewMemoryBusinesses()
	Seed(repo, n)
	// The four storage choices behind one interface, loaded with the same rows.
	scan, columns := repository.NewScanIndex(), repository.NewColumnIndex()
	geo, quad := repository.NewGeohashIndex(), repository.NewQuadtreeIndex()
	lbs := service.NewLBS(repo, geo, quad)
	start := time.Now()
	lbs.Sync()
	fmt.Fprintf(w, "PinDrop: %d businesses indexed (geohash + quadtree) in %v\n", n, time.Since(start).Round(time.Millisecond))
	points := make([]domain.Point, 0, n)
	for _, c := range repo.ChangesSince(0) {
		scan.Put(c.Business.ID, c.Business.Loc)
		columns.Put(c.Business.ID, c.Business.Loc)
		points = append(points, c.Business.Loc)
	}
	sf := cities[0].c

	section(w, "1. Four ways to find businesses within 500 m (average of 50 queries)")
	r := rand.New(rand.NewPCG(3, 4))
	queries := make([]domain.Point, 50)
	for i := range queries {
		queries[i] = domain.Point{Lat: sf.Lat + r.NormFloat64()*0.02, Lon: sf.Lon + r.NormFloat64()*0.02}
	}
	methods := []struct {
		name string
		ix   repository.SpatialIndex
	}{{"full table scan", scan}, {"lat index + lon index", columns}, {"geohash (9 cells)", geo}, {"quadtree", quad}}
	fmt.Fprintf(w, "%-24s %14s %8s %12s\n", "method", "rows examined", "found", "time/query")
	for _, m := range methods {
		ex, found := 0, 0
		t := time.Now()
		for _, q := range queries {
			h, e := m.ix.Within(q, 500)
			ex, found = ex+e, found+len(h)
		}
		fmt.Fprintf(w, "%-24s %14d %8d %12v\n", m.name, ex/len(queries), found/len(queries), (time.Since(t) / time.Duration(len(queries))).Round(time.Microsecond))
	}

	section(w, "2. Why one column index is not enough, and what a geohash is")
	fmt.Fprintf(w, "A B-tree sorts by one column, so the latitude index returns a strip around the whole planet.\n")
	for p := 2; p <= 7; p++ {
		h := geohash.Encode(sf, p)
		b := geohash.Bounds(h)
		fmt.Fprintf(w, "  %-8s cell %8.0f m x %8.0f m\n", h,
			domain.Distance(domain.Point{Lat: b.MinLat, Lon: b.MinLon}, domain.Point{Lat: b.MinLat, Lon: b.MaxLon}), domain.Distance(domain.Point{Lat: b.MinLat, Lon: b.MinLon}, domain.Point{Lat: b.MaxLat, Lon: b.MinLon}))
	}
	fmt.Fprintf(w, "  500 m radius -> precision %d\n", geohash.PrecisionFor(sf, 500))

	section(w, "3. The boundary problem (bad design next to the fix)")
	a, b := domain.Point{Lat: 51.5, Lon: -0.0001}, domain.Point{Lat: 51.5, Lon: 0.0001}
	fmt.Fprintf(w, "Either side of the prime meridian, %.0f m apart: %s vs %s (no shared prefix)\n",
		domain.Distance(a, b), geohash.Encode(a, 6), geohash.Encode(b, 6))
	missed, total := 0, 0
	for _, q := range queries {
		truth, _ := scan.Within(q, 500)
		total += len(truth)
		missed += len(truth) - len(geo.WithinOwnCellOnly(q, 500))
	}
	nine := 0
	for _, q := range queries {
		h, _ := geo.Within(q, 500)
		nine += len(h)
	}
	fmt.Fprintf(w, "  searching ONLY my cell:   missed %d of %d results (%.0f%%)\n", missed, total, 100*float64(missed)/float64(total))
	fmt.Fprintf(w, "  my cell + 8 neighbours:   missed %d of %d results\n", total-nine, total)

	section(w, "4. Quadtree adapts to density; a fixed grid cannot")
	st := quad.Stats()
	fmt.Fprintf(w, "Quadtree: %d nodes, %d leaves, max depth %d, ~%.1f MB (leaf capacity %d)\n",
		st.Nodes, st.Leaves, st.MaxDepth, float64(st.Bytes)/1e6, quadtree.LeafCapacity)
	counts := map[string]int{}
	for _, p := range points {
		counts[geohash.Encode(p, 4)]++
	}
	biggest := 0
	for _, c := range counts {
		biggest = max(biggest, c)
	}
	fmt.Fprintf(w, "Fixed grid (geohash-4, ~39x20 km): %d non-empty cells, fullest holds %d, average %.1f\n",
		len(counts), biggest, float64(n)/float64(len(counts)))
	for _, q := range []struct {
		name string
		p    domain.Point
	}{{"downtown", sf}, {"mid-Pacific", domain.Point{Lon: -150}}} {
		hits, ex := quad.Nearest(q.p, 3)
		fmt.Fprintf(w, "3 nearest from %-12s examined %4d rows, closest %.0f m, 3rd %.0f m\n",
			q.name+":", ex, hits[0].Meters, hits[2].Meters)
	}

	section(w, "5. Caching by geohash, not by raw GPS coordinate")
	exact := lru.New[domain.Point, bool](1000)
	for i := 0; i < 200; i++ { // one user standing still, GPS jitter of a few metres
		p := domain.Point{Lat: sf.Lat + r.NormFloat64()*0.00003, Lon: sf.Lon + r.NormFloat64()*0.00003}
		if _, ok := exact.Get(p); !ok {
			exact.Put(p, true)
		}
		lbs.Search(p, 500, 10)
	}
	h1, m1 := exact.Counters()
	h2, m2 := lbs.CellCache.Counters()
	fmt.Fprintf(w, "200 jittery requests, key = exact coordinate: %d hits / %d misses\n", h1, m1)
	fmt.Fprintf(w, "200 jittery requests, key = geohash cell:     %d hits / %d misses\n", h2, m2)

	section(w, "6. Business updates reach search only after the replica syncs")
	spot := sf
	nb := repo.Upsert(domain.Business{Name: "Brand New Noodle Bar", Category: "restaurant", Loc: spot})
	has := func() bool {
		for _, res := range lbs.Search(spot, 100, 100) {
			if res.ID == nb.ID {
				return true
			}
		}
		return false
	}
	fmt.Fprintf(w, "written to primary; visible in search before sync? %v\n", has())
	applied := lbs.Sync()
	fmt.Fprintf(w, "after applying %d change(s) and invalidating its cells: %v\n", applied, has())
}
