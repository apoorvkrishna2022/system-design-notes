// Package transport exposes the cluster over HTTP. It only translates requests
// into service calls and results into JSON or HTML.
package transport

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"prototypes/05-consistent-hashing/internal/service"
)

type handler struct{ cluster *service.Cluster }

// NewHandler builds the routes for a cluster.
func NewHandler(c *service.Cluster) http.Handler {
	h := handler{c}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /get", h.get)
	mux.HandleFunc("GET /ring", h.ring)
	mux.HandleFunc("POST /nodes", h.addNode)
	mux.HandleFunc("DELETE /nodes", h.removeNode)
	mux.HandleFunc("GET /stats", h.stats)
	mux.HandleFunc("GET /{$}", h.page)
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing ?key=", http.StatusBadRequest)
		return
	}
	writeJSON(w, h.cluster.Get(key))
}

func (h handler) ring(w http.ResponseWriter, _ *http.Request) { writeJSON(w, h.cluster.Ring()) }

func (h handler) stats(w http.ResponseWriter, _ *http.Request) { writeJSON(w, h.cluster.Stats()) }

func (h handler) addNode(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	weight, _ := strconv.Atoi(r.URL.Query().Get("weight"))
	if name == "" || weight > 10 {
		http.Error(w, "need ?name= and weight <= 10", http.StatusBadRequest)
		return
	}
	h.cluster.AddNode(name, weight)
	h.ring(w, r)
}

func (h handler) removeNode(w http.ResponseWriter, r *http.Request) {
	h.cluster.KillNode(r.URL.Query().Get("name"))
	h.ring(w, r)
}

// page draws the ring as SVG: one tick per virtual node, coloured by owner.
func (h handler) page(w http.ResponseWriter, _ *http.Request) {
	view := h.cluster.Ring()
	colour := map[string]int{}
	for i, n := range view.Nodes {
		colour[n] = i * 360 / max(len(view.Nodes), 1)
	}
	var svg, legend strings.Builder
	for _, p := range view.Points {
		a := 2 * math.Pi * float64(p.Position) / float64(uint64(1)<<32)
		x, y := math.Sin(a), -math.Cos(a)
		fmt.Fprintf(&svg, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="hsl(%d,70%%,45%%)"/>`,
			200+150*x, 200+150*y, 200+185*x, 200+185*y, colour[p.Node])
	}
	escape := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace
	for _, n := range view.Nodes {
		fmt.Fprintf(&legend, `<li style="color:hsl(%d,70%%,35%%)">%s: %.1f%% of the ring</li>`, colour[n], escape(n), 100*view.Ownership[n])
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><title>RingRouter</title><body style="font-family:sans-serif">
<h2>Hash ring (%d virtual nodes)</h2><svg width="400" height="400">%s</svg><ul>%s</ul>
<p>Add or remove nodes with curl, then reload.</p>`, view.VNodes, svg.String(), legend.String())
}
