package demo

import (
	"path/filepath"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/domain"
	"prototypes/17-nearby-friends/internal/pubsub"
	"prototypes/17-nearby-friends/internal/repository"
	"prototypes/17-nearby-friends/internal/service"
)

// App is the whole system in one process.
type App struct {
	*service.Deployment
	Bus   *pubsub.Discovery
	Close func() error
}

// Build wires repositories -> service: two connection servers, three pub/sub
// nodes and the shared stores. History is persisted under dir.
func Build(dir string, c *clock.Clock) (*App, error) {
	history, err := repository.OpenHistory(filepath.Join(dir, "history.jsonl"))
	if err != nil {
		return nil, err
	}
	bus := pubsub.NewDiscovery(c.Now, 3*time.Second, "pubsub-1", "pubsub-2", "pubsub-3")
	d := service.NewDeployment(&service.Backend{
		Friends: repository.NewMemoryFriends(),
		Cache:   repository.NewTTLLocations(c.Now, 10*time.Minute),
		History: history,
		Bus:     bus,
		Radius:  5 * domain.Mile,
		Now:     c.Now,
	}, "ws-A", "ws-B")
	return &App{d, bus, history.Close}, nil
}
