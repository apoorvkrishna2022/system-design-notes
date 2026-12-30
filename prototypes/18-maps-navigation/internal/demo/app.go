// Package demo wires the system and narrates it.
package demo

import (
	"path/filepath"

	"prototypes/18-maps-navigation/internal/repository"
	"prototypes/18-maps-navigation/internal/roadgen"
	"prototypes/18-maps-navigation/internal/service"
	"prototypes/18-maps-navigation/internal/stream"
	"prototypes/18-maps-navigation/internal/transport"
)

// App is the wired system.
type App struct {
	transport.Services
	Net       *roadgen.Network
	Roads     *repository.TiledRoads
	Locations *repository.FileLocations
	Dir       string
	TileFiles int
	TileBytes int
}

// Build runs the "offline pipeline" (write routing tiles into dir) and wires
// repositories -> services.
func Build(dir string) (*App, error) {
	net := roadgen.Generate(42)
	files, bytes, err := repository.WriteTiles(net, dir)
	if err != nil {
		return nil, err
	}
	locs, err := repository.OpenLocations(filepath.Join(dir, "locations.jsonl"))
	if err != nil {
		return nil, err
	}
	roads := repository.OpenTiledRoads(net, dir, 512)
	traffic := repository.NewMemoryTraffic()
	log := stream.NewLog[service.Report]()
	return &App{
		Services: transport.Services{
			Nav:       service.NewNavigation(roads, traffic, repository.NewIndexedRoutes()),
			Locations: service.NewLocations(locs, log),
			Estimator: service.NewTrafficEstimator(roads, traffic, log),
			Tiles:     service.NewTiles(net),
		},
		Net: net, Roads: roads, Locations: locs, Dir: dir, TileFiles: files, TileBytes: bytes,
	}, nil
}
