// Package transport maps HTTP to the services.
package transport

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/polyline"
	"prototypes/18-maps-navigation/internal/service"
	"prototypes/18-maps-navigation/internal/tile"
)

//go:embed map.html
var mapPage []byte

// Services is what the handlers need.
type Services struct {
	Nav       *service.Navigation
	Locations *service.Locations
	Estimator *service.TrafficEstimator
	Tiles     *service.Tiles
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := 400
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrNoRoute) {
		code = 404
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func routeJSON(r domain.Route) map[string]any {
	pts := make([]domain.Point, len(r.Path))
	for i, p := range r.Path {
		pts[i] = p.Pos
	}
	return map[string]any{
		"distance_m": int(r.Meters), "duration_s": int(r.Seconds), "nodes": len(r.Path),
		"settled": r.Settled, "polyline": polyline.Encode(pts),
	}
}

func NewHandler(s Services) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/nav", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		from, err := s.Nav.Geocode(q.Get("origin"))
		if err != nil {
			fail(w, err)
			return
		}
		to, err := s.Nav.Geocode(q.Get("destination"))
		if err != nil {
			fail(w, err)
			return
		}
		route, err := s.Nav.Plan(q.Get("user"), from, to)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, routeJSON(route))
	})
	mux.HandleFunc("GET /v1/trip", func(w http.ResponseWriter, r *http.Request) {
		route, ok := s.Nav.Trip(r.URL.Query().Get("user"))
		if !ok {
			fail(w, domain.ErrNotFound)
			return
		}
		writeJSON(w, 200, routeJSON(route))
	})
	mux.HandleFunc("POST /v1/locations", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			User string          `json:"user"`
			Locs []domain.Sample `json:"locs"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			fail(w, service.ErrBadBatch)
			return
		}
		n, err := s.Locations.Ingest(body.User, body.Locs)
		if err != nil {
			fail(w, err)
			return
		}
		// A real system consumes the stream asynchronously; do it right away here.
		changed, err := s.Estimator.Process()
		if err != nil {
			fail(w, err)
			return
		}
		reroutes := []service.Reroute{}
		for _, t := range changed {
			rs, err := s.Nav.OnTraffic(t)
			if err != nil {
				fail(w, err)
				return
			}
			reroutes = append(reroutes, rs...)
		}
		writeJSON(w, 200, map[string]any{"stored": n, "tiles_slowed": len(changed), "reroutes": reroutes})
	})
	mux.HandleFunc("POST /v1/incidents", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		lat, e1 := strconv.ParseFloat(q.Get("lat"), 64)
		lon, e2 := strconv.ParseFloat(q.Get("lon"), 64)
		if e1 != nil || e2 != nil {
			fail(w, domain.ErrNotFound)
			return
		}
		out, err := s.Nav.ReportIncident(domain.Point{Lat: lat, Lon: lon}, 1000, 0.1)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, map[string]any{"reroutes": out})
	})
	mux.HandleFunc("GET /v1/tiles/{z}/{x}/{y}", func(w http.ResponseWriter, r *http.Request) {
		z, e1 := strconv.Atoi(r.PathValue("z"))
		x, e2 := strconv.Atoi(r.PathValue("x"))
		y, e3 := strconv.Atoi(strings.TrimSuffix(r.PathValue("y"), ".svg"))
		if e1 != nil || e2 != nil || e3 != nil || z < 9 || z > 18 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
			fail(w, errors.New("want /v1/tiles/{z 9..18}/{x}/{y}.svg"))
			return
		}
		svg, hit := s.Tiles.Render(tile.Tile{Z: z, X: x, Y: y})
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400") // static: let a CDN keep it
		w.Header().Set("X-Cache", map[bool]string{true: "HIT", false: "MISS"}[hit])
		w.Write(svg)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(mapPage)
	})
	return mux
}
