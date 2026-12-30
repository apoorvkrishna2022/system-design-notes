// Package app is the composition root: it chooses the concrete repositories
// and plugs them into the services. main and the demo share it.
package app

import (
	"net/http"
	"path/filepath"
	"time"

	"prototypes/08-url-shortener/internal/bloom"
	"prototypes/08-url-shortener/internal/lru"
	"prototypes/08-url-shortener/internal/ratelimit"
	"prototypes/08-url-shortener/internal/repository"
	"prototypes/08-url-shortener/internal/service"
	"prototypes/08-url-shortener/internal/transport"
)

type App struct {
	Store     *repository.ShardedStore
	Counter   *repository.FileCounter
	Shortener *service.Service
	Analytics *service.Analytics
}

// Build assembles one web server over the data in dir.
func Build(dir string, dbLatency time.Duration) (*App, error) {
	store, err := repository.OpenShardedStore(dir, 4, dbLatency)
	if err != nil {
		return nil, err
	}
	// Start at 100000 so that unscrambled codes would already be 3 characters.
	counter, err := repository.OpenFileCounter(filepath.Join(dir, "counter"), 100000)
	if err != nil {
		return nil, err
	}
	a := &App{Store: store, Counter: counter,
		Analytics: service.NewAnalytics(repository.NewMemoryStats(), 1024, 0)}
	a.ColdCache()
	return a, nil
}

// ColdCache (re)builds the service with an empty cache, as after a restart.
func (a *App) ColdCache() {
	a.Shortener = service.New(a.Store, a.Store, lru.New(1000, time.Now),
		service.NewIDGen(a.Counter, 100), bloom.New(100000, 0.01), time.Now)
}

// Handler returns the HTTP API with the given rate limit and redirect status.
func (a *App) Handler(rate, burst float64, redirectStatus int) http.Handler {
	return transport.NewHandler(a.Shortener, a.Analytics, ratelimit.New(rate, burst, time.Now), redirectStatus)
}

func (a *App) Close() {
	a.Analytics.Close()
	a.Store.Close()
}
