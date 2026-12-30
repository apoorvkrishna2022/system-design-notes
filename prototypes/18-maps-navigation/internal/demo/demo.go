package demo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httputil"
	"os"
	"time"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/mobile"
	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/roadgen"
	"prototypes/18-maps-navigation/internal/routing"
	"prototypes/18-maps-navigation/internal/service"
	"prototypes/18-maps-navigation/internal/tile"
)

func section(w io.Writer, s string) { fmt.Fprintf(w, "\n=== %s ===\n", s) }

// Run executes every scenario.
func Run(w io.Writer) error {
	dir, err := os.MkdirTemp("", "roadweaver")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	app, err := Build(dir)
	if err != nil {
		return err
	}
	defer app.Locations.Close()
	edges := 0
	for _, e := range app.Net.Edges {
		edges += len(e)
	}
	fmt.Fprintf(w, "RoadWeaver: generated %d intersections and %d directed road segments (~51 km square)\n", len(app.Net.Pos), edges)

	tiles(w, app)
	routingTiles(w, app, edges)
	if err := algorithms(w, app); err != nil {
		return err
	}
	batching(w, app)
	if err := liveTraffic(w, app); err != nil {
		return err
	}
	return whoIsAffected(w, app)
}

func tiles(w io.Writer, app *App) {
	section(w, "1. Map tiles: the client computes which images it needs")
	p := service.Landmarks["stadium"]
	for _, z := range []int{0, 6, 12, 16} {
		t := tile.At(p, z)
		fmt.Fprintf(w, "  zoom %2d: tile %5d/%5d quadkey %-16q of %d tiles in the world\n", z, t.X, t.Y, t.Quadkey(), 1<<(2*z))
	}
	view := tile.Viewport(p, 14, 768, 512)
	total := 0
	for _, t := range view {
		svg, _ := app.Tiles.Render(t)
		total += len(svg)
	}
	fmt.Fprintf(w, "  a 768x512 screen at zoom 14 needs %d tiles: %d KB as vectors vs %d KB as raw pixels\n",
		len(view), total/1024, len(view)*256*256*3/1024)
	hits := 0
	moved := tile.Viewport(domain.Point{Lat: p.Lat, Lon: p.Lon + 0.022}, 14, 768, 512)
	for _, t := range moved {
		if _, hit := app.Tiles.Render(t); hit {
			hits++
		}
	}
	fmt.Fprintf(w, "  after panning one tile east, %d of %d tiles come from the cache (the CDN's job)\n", hits, len(moved))
}

func routingTiles(w io.Writer, app *App, edges int) {
	section(w, "2. Routing tiles: the road graph cut into files (offline pipeline)")
	raw, _ := json.Marshal(app.Net.Edges)
	fmt.Fprintf(w, "  %d tile files over 3 levels, %d KB with delta+varint coding\n", app.TileFiles, app.TileBytes/1024)
	fmt.Fprintf(w, "  the same %d segments as JSON: %d KB\n", edges, len(raw)/1024)
}

func free(from, to domain.NodeID, e domain.Edge) float64 { return e.Meters / e.Class.Speed() }

type algorithm struct {
	name string
	run  func(routing.Graph, domain.Place, domain.Place, routing.Cost) (domain.Route, error)
}

func pruneHard(g routing.Graph, from, to domain.Place, cost routing.Cost) (domain.Route, error) {
	return routing.HierarchicalWith(g, from, to, cost, routing.Radii{Local: 300, Arterial: 1500})
}

var algorithmList = []algorithm{{"Dijkstra", routing.Dijkstra}, {"A*", routing.AStar},
	{"hierarchical", routing.Hierarchical}, {"hier. greedy", pruneHard}}

func algorithms(w io.Writer, app *App) error {
	section(w, "3. Shortest path: Dijkstra vs A* vs hierarchical")
	trips := []struct {
		name     string
		from, to domain.Place
	}{
		{"short trip", app.Net.At(100, 100), app.Net.At(112, 115)},
		{"cross-city", app.Net.At(19, 21), app.Net.At(235, 229)},
	}
	for _, trip := range trips {
		fmt.Fprintf(w, "%s (%.1f km apart)\n", trip.name, domain.Distance(trip.from.Pos, trip.to.Pos)/1000)
		fmt.Fprintf(w, "  %-13s %8s %8s %9s %11s %10s\n", "algorithm", "settled", "ETA", "distance", "tile files", "KB loaded")
		for _, a := range algorithmList {
			roads := repository.OpenTiledRoads(app.Net, app.Dir, 1000) // cold cache
			r, err := a.run(roads, trip.from, trip.to, free)
			if err != nil {
				return err
			}
			loads, b := roads.Usage()
			fmt.Fprintf(w, "  %-13s %8d %7.1fm %7.1fkm %11d %10d\n", a.name, r.Settled, r.Seconds/60, r.Meters/1000, loads[0]+loads[1]+loads[2], b/1024)
		}
	}
	mem := repository.NewMemoryRoads(app.Net)
	r := rand.New(rand.NewPCG(9, 9))
	var settled [4]int
	var took [4]time.Duration
	var extra, worst [4]float64
	const n = 25
	for range n {
		from := app.Net.At(r.IntN(roadgen.Side), r.IntN(roadgen.Side))
		to := app.Net.At(r.IntN(roadgen.Side), r.IntN(roadgen.Side))
		var secs [4]float64
		for i, a := range algorithmList {
			start := time.Now()
			route, err := a.run(mem, from, to, free)
			if err != nil {
				return err
			}
			took[i] += time.Since(start)
			settled[i] += route.Settled
			secs[i] = route.Seconds
		}
		for i := range secs {
			over := 100 * (secs[i]/secs[0] - 1)
			extra[i], worst[i] = extra[i]+over, max(worst[i], over)
		}
	}
	fmt.Fprintf(w, "average of %d random trips (graph in memory):\n", n)
	for i, a := range algorithmList {
		fmt.Fprintf(w, "  %-13s settled %6d nodes in %8v; routes %4.1f%% over optimal on average, %4.1f%% worst\n",
			a.name, settled[i]/n, (took[i] / n).Round(100*time.Microsecond), extra[i]/n+0, worst[i])
	}
	fmt.Fprintln(w, "  pruning is a heuristic: this tidy grid forgives generous radii, not greedy ones (300 m / 1.5 km; if pruning cuts every path it falls back to A*)")
	return nil
}

// requestSize is the number of bytes an HTTP upload really occupies.
func requestSize(samples []domain.Sample) int {
	body, _ := json.Marshal(map[string]any{"user": "u1", "locs": samples})
	req, _ := http.NewRequest("POST", "http://maps.example/v1/locations", bytes.NewReader(body))
	dump, _ := httputil.DumpRequestOut(req, true)
	return len(dump)
}

func batching(w io.Writer, app *App) {
	section(w, "4. Location updates: batch on the phone, back off on failure")
	const phones, seconds = 100, 120
	var single, batched, singleBytes, batchedBytes int
	for p := range phones {
		user := fmt.Sprintf("batch%d", p)
		b := &mobile.Batcher{Upload: func(s []domain.Sample) error {
			batchedBytes += requestSize(s)
			_, err := app.Services.Locations.Ingest(user, s)
			return err
		}}
		for t := range int64(seconds) {
			s := domain.Sample{Point: domain.Point{Lat: 0, Lon: 0}, TS: 1000 + t}
			single++
			singleBytes += requestSize([]domain.Sample{s})
			b.Add(s)
		}
		b.Flush(1000 + seconds)
		batched += b.Requests
	}
	fmt.Fprintf(w, "  %d phones, 1 fix/s for %d s: unbatched %d requests (%d KB); every %d s: %d requests (%d KB)\n",
		phones, seconds, single, singleBytes/1024, mobile.BatchEvery, batched, batchedBytes/1024)

	// Failure: the service is down, and one acknowledgement gets lost.
	lostAck := true
	b := &mobile.Batcher{}
	var now int64
	b.Upload = func(s []domain.Sample) error {
		if now >= 30 && now < 90 {
			return errors.New("503")
		}
		_, err := app.Services.Locations.Ingest("flaky", s)
		if err == nil && lostAck {
			lostAck = false
			return errors.New("stored, but the reply was lost")
		}
		return err
	}
	for now = 1; now <= 150; now++ {
		b.Add(domain.Sample{TS: now})
	}
	b.Flush(150)
	fmt.Fprintf(w, "  60 s outage + 1 lost reply: %d attempts, %d failed (backoff 1,2,4,8...), %d pending\n", b.Requests, b.Failures, b.Pending())
	fmt.Fprintf(w, "  server holds %d of 150 fixes, none duplicated thanks to the (user, timestamp) key\n",
		len(app.Locations.History("flaky")))
	app.Estimator.Process() // consume what is in the stream so far
}

// probe replays a phone crawling along a path at a fraction of free flow.
func probe(app *App, user string, path []domain.Place, speedFraction float64) error {
	ts := 5000.0
	var samples []domain.Sample
	for i, p := range path {
		if i > 0 {
			ts += domain.Distance(path[i-1].Pos, p.Pos) / (domain.MaxSpeed * speedFraction)
		}
		samples = append(samples, domain.Sample{Point: p.Pos, TS: int64(ts)})
	}
	_, err := app.Services.Locations.Ingest(user, samples)
	return err
}

func liveTraffic(w io.Writer, app *App) error {
	section(w, "5. Live traffic from phones, adaptive ETA and rerouting")
	from, err := app.Nav.Geocode("harbor")
	if err != nil {
		return err
	}
	to, err := app.Nav.Geocode("airport")
	if err != nil {
		return err
	}
	route, err := app.Nav.Plan("maya", from, to)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "  maya starts harbor -> airport: %.1f km, ETA %.1f min\n", route.Meters/1000, route.Seconds/60)
	jam := route.Path[len(route.Path)/2 : len(route.Path)/2+15]
	for i := range 4 {
		if err := probe(app, fmt.Sprintf("probe%d", i), jam, 0.08); err != nil {
			return err
		}
	}
	changed, err := app.Estimator.Process()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "  4 other phones crawl along %d segments ahead of her; estimator flags routing tiles %v\n", len(jam)-1, changed)
	old, err := app.Nav.ETA(route.Path)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "  her ETA on the planned road is now %.1f min\n", old/60)
	for _, t := range changed {
		res, err := app.Nav.OnTraffic(t)
		if err != nil {
			return err
		}
		for _, r := range res {
			if r.Switched {
				fmt.Fprintf(w, "  rerouted %s: %.1f min -> %.1f min\n", r.User, r.OldETA/60, r.NewETA/60)
			}
		}
	}
	return nil
}

func whoIsAffected(w io.Writer, app *App) error {
	section(w, "6. An accident on one tile: which of 400 navigating users are affected?")
	exact, indexed, super := repository.NewScanRoutes(), repository.NewIndexedRoutes(), repository.NewSupertileRoutes()
	mem := repository.NewMemoryRoads(app.Net)
	r := rand.New(rand.NewPCG(4, 4))
	near := func(v int) int { return min(max(v+r.IntN(81)-40, 0), roadgen.Side-1) }
	for i := range 400 {
		row, col := r.IntN(roadgen.Side), r.IntN(roadgen.Side)
		route, err := routing.Hierarchical(mem, app.Net.At(row, col), app.Net.At(near(row), near(col)), free)
		if err != nil {
			return err
		}
		a := repository.ActiveRoute{User: fmt.Sprintf("u%d", i), Route: route}
		exact.Put(a)
		indexed.Put(a)
		super.Put(a)
	}
	accident := app.Net.At(128, 128).ID.Tile()
	truth := map[string]bool{}
	for _, u := range exact.Through(accident) {
		truth[u] = true
	}
	fmt.Fprintf(w, "  %-22s %8s %9s %12s %7s\n", "index", "entries", "reported", "false alarms", "missed")
	for _, x := range []struct {
		name string
		ix   repository.ActiveRouteRepository
	}{{"scan every user", exact}, {"tile -> users", indexed}, {"origin + supertile", super}} {
		start := time.Now()
		got := x.ix.Through(accident)
		took := time.Since(start)
		wrong, found := 0, 0
		for _, u := range got {
			if truth[u] {
				found++
			} else {
				wrong++
			}
		}
		fmt.Fprintf(w, "  %-22s %8d %9d %12d %7d   (%v)\n", x.name, x.ix.Entries(), len(got), wrong, len(truth)-found, took.Round(time.Microsecond))
	}
	return nil
}
