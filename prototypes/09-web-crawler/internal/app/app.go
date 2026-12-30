// Package app is the composition root: it chooses concrete repositories and
// plugs them into the crawler. main, the HTTP handlers' callers and the demo
// share it.
package app

import (
	"time"

	"prototypes/09-web-crawler/internal/dnscache"
	"prototypes/09-web-crawler/internal/fakeweb"
	"prototypes/09-web-crawler/internal/repository"
	"prototypes/09-web-crawler/internal/service"
)

// Options select between the good design and the alternatives.
type Options struct {
	Config     service.Config
	Naive      bool // FIFO frontier instead of Mercator
	NoDNSCache bool
	NoSeeds    bool   // for resuming from a checkpoint
	ContentDir string // empty: do not store pages
	Checkpoint string // empty: no checkpoints
}

func Defaults() Options {
	return Options{Config: service.Config{
		Workers: 8, Delay: 3 * time.Millisecond, DelayUnit: time.Millisecond,
		Timeout: 40 * time.Millisecond, Limits: service.DefaultLimits, RespectRobots: true,
	}}
}

// App is one crawler plus handles on the things worth inspecting.
type App struct {
	Crawler *service.Crawler
	Web     *fakeweb.Web
	DNS     *fakeweb.DNS
	Content *repository.ContentDir
	Monitor *service.Monitor
	Images  *service.ImageCounter
}

func Build(o Options) *App {
	web, dns := fakeweb.New(2 * time.Millisecond)
	a := &App{Web: web, DNS: dns, Monitor: &service.Monitor{Phrase: fakeweb.Protected}, Images: &service.ImageCounter{}}
	deps := service.Deps{
		Frontier: repository.NewMercator(3 * o.Config.Workers),
		Seen:     repository.ExactSeen{},
		Prints:   repository.NewFingerprints(),
		Web:      web,
		DNS:      dnscache.New(dns, time.Minute),
		Modules:  []service.Module{a.Monitor, a.Images},
	}
	if o.Naive {
		deps.Frontier = repository.NewFIFO()
		o.Config.RespectRobots = false
	}
	if o.NoDNSCache {
		deps.DNS = dns
	}
	if o.ContentDir != "" {
		a.Content = repository.NewContentDir(o.ContentDir)
		deps.Modules = append(deps.Modules, service.Archive{Repo: a.Content})
	}
	if o.Checkpoint != "" {
		deps.Checkpoint = repository.CheckpointFile(o.Checkpoint)
	}
	a.Crawler = service.New(o.Config, deps)
	if !o.NoSeeds {
		a.Crawler.Seed(fakeweb.Seeds...)
	}
	return a
}
