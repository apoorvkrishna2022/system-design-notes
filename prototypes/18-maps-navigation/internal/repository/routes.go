package repository

import (
	"slices"
	"sync"

	"prototypes/18-maps-navigation/internal/domain"
	"prototypes/18-maps-navigation/internal/roadgen"
)

// ActiveRoute is a trip in progress.
type ActiveRoute struct {
	User  string
	Route domain.Route
}

// ActiveRouteRepository answers the rerouting question: whose trip passes
// through this routing tile? Three implementations trade storage for accuracy.
type ActiveRouteRepository interface {
	Put(a ActiveRoute)
	Get(user string) (ActiveRoute, bool)
	Through(tile int) []string
	Entries() int // index entries examined or stored, to compare cost
}

type routes struct {
	mu sync.Mutex
	m  map[string]ActiveRoute
}

func (r *routes) Get(user string) (ActiveRoute, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.m[user]
	return a, ok
}

func tilesOf(path []domain.Place) map[int]bool {
	t := map[int]bool{}
	for _, p := range path {
		t[p.ID.Tile()] = true
	}
	return t
}

// ScanRoutes keeps user -> tiles and scans every user on each incident.
type ScanRoutes struct{ routes }

func NewScanRoutes() *ScanRoutes { return &ScanRoutes{routes{m: map[string]ActiveRoute{}}} }

func (r *ScanRoutes) Put(a ActiveRoute) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[a.User] = a
}

func (r *ScanRoutes) Through(tile int) (out []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for u, a := range r.m {
		if tilesOf(a.Route.Path)[tile] {
			out = append(out, u)
		}
	}
	slices.Sort(out)
	return out
}

func (r *ScanRoutes) Entries() (n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.m {
		n += len(tilesOf(a.Route.Path))
	}
	return n
}

// IndexedRoutes keeps the inverted index tile -> users.
type IndexedRoutes struct {
	routes
	byTile map[int]map[string]bool
}

func NewIndexedRoutes() *IndexedRoutes {
	return &IndexedRoutes{routes{m: map[string]ActiveRoute{}}, map[int]map[string]bool{}}
}

func (r *IndexedRoutes) Put(a ActiveRoute) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.m[a.User]; ok {
		for t := range tilesOf(old.Route.Path) {
			delete(r.byTile[t], a.User)
		}
	}
	r.m[a.User] = a
	for t := range tilesOf(a.Route.Path) {
		if r.byTile[t] == nil {
			r.byTile[t] = map[string]bool{}
		}
		r.byTile[t][a.User] = true
	}
}

func (r *IndexedRoutes) Through(tile int) (out []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for u := range r.byTile[tile] {
		out = append(out, u)
	}
	slices.Sort(out)
	return out
}

func (r *IndexedRoutes) Entries() (n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, users := range r.byTile {
		n += len(users)
	}
	return n
}

// SupertileRoutes is the chapter's compression: keep only the smallest
// ancestor tile holding both origin and destination (r, super(r), ...). Tiny,
// but approximate in BOTH directions: the route may miss a tile inside the
// square, or swing outside it.
type SupertileRoutes struct{ routes }

func NewSupertileRoutes() *SupertileRoutes {
	return &SupertileRoutes{routes{m: map[string]ActiveRoute{}}}
}

func (r *SupertileRoutes) Put(a ActiveRoute) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[a.User] = a
}

func rowCol(tile, level int) (int, int) {
	return (tile / roadgen.TilesSide) >> level, (tile % roadgen.TilesSide) >> level
}

func (r *SupertileRoutes) Through(tile int) (out []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for u, a := range r.m {
		p := a.Route.Path
		from, to := p[0].ID.Tile(), p[len(p)-1].ID.Tile()
		level := 0
		for {
			fr, fc := rowCol(from, level)
			tr, tc := rowCol(to, level)
			if fr == tr && fc == tc {
				break
			}
			level++
		}
		fr, fc := rowCol(from, level)
		ir, ic := rowCol(tile, level)
		if fr == ir && fc == ic {
			out = append(out, u)
		}
	}
	slices.Sort(out)
	return out
}

func (r *SupertileRoutes) Entries() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m) * 2 // origin tile + covering ancestor
}
