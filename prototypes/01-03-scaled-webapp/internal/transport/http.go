package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"prototypes/01-03-scaled-webapp/internal/balancer"
)

// Admin lists the things the HTTP admin endpoints can do to the deployment.
type Admin struct {
	KillWeb  func(name string) bool
	Failover func() (newPrimary string, lost int, err error)
	Stats    func(io.Writer)
	Static   func(path string) string // through the CDN
}

// NewHTTP is the public API in front of the load balancer.
func NewHTTP(lb *balancer.LB[*Node], admin Admin) http.Handler {
	mux := http.NewServeMux()
	forward := func(w http.ResponseWriter, req Request) {
		var res Response
		err := lb.Do(func(n *Node) (err error) { res, err = n.Serve(req); return err })
		if err != nil {
			res.Status = 503
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Served-By", res.Server)
		w.WriteHeader(res.Status)
		json.NewEncoder(w).Encode(res)
	}
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		forward(w, Request{Op: "login", User: r.FormValue("user")})
	})
	mux.HandleFunc("POST /posts", func(w http.ResponseWriter, r *http.Request) {
		forward(w, Request{Op: "post", Token: r.Header.Get("X-Token"),
			Text: r.FormValue("text"), Media: r.FormValue("media") != ""})
	})
	mux.HandleFunc("GET /timeline/{user}", func(w http.ResponseWriter, r *http.Request) {
		min, _ := strconv.Atoi(r.URL.Query().Get("min_lsn"))
		forward(w, Request{Op: "timeline", Token: r.Header.Get("X-Token"),
			ForUser: r.PathValue("user"), MinLSN: min})
	})
	mux.HandleFunc("GET /static/app.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		fmt.Fprintln(w, admin.Static("/app.css"))
	})
	mux.HandleFunc("POST /admin/kill-web", func(w http.ResponseWriter, r *http.Request) {
		if !admin.KillWeb(r.FormValue("name")) {
			http.Error(w, "no such server", http.StatusNotFound)
			return
		}
		fmt.Fprintln(w, "killed", r.FormValue("name"))
	})
	mux.HandleFunc("POST /admin/failover", func(w http.ResponseWriter, _ *http.Request) {
		name, lost, err := admin.Failover()
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		fmt.Fprintf(w, "promoted %s, %d writes lost\n", name, lost)
	})
	mux.HandleFunc("GET /admin/stats", func(w http.ResponseWriter, _ *http.Request) { admin.Stats(w) })
	return mux
}
