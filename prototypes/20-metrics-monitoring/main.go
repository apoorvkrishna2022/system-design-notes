// Command 20-metrics-monitoring is "watchtower", a teaching-size metrics and
// alerting system in the style of Prometheus. This file only wires layers.
package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"prototypes/20-metrics-monitoring/internal/channel"
	"prototypes/20-metrics-monitoring/internal/demo"
	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/queue"
	"prototypes/20-metrics-monitoring/internal/repository"
	"prototypes/20-metrics-monitoring/internal/service"
	"prototypes/20-metrics-monitoring/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8020", "HTTP listen address")
	flag.Parse()

	dir, err := os.MkdirTemp("", "watchtower-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if *serve {
		err = runServer(dir, *addr)
	} else {
		err = demo.Run(os.Stdout, dir)
	}
	if err != nil {
		os.RemoveAll(dir)
		log.Fatal(err)
	}
}

func now() int64 { return time.Now().UnixMilli() }

// runServer makes the system monitor itself: it exposes /metrics, scrapes it,
// and runs alert rules on the result. Push extra metrics to make alerts fire.
func runServer(dir, addr string) error {
	db, err := repository.OpenDurableStore(dir, 1000)
	if err != nil {
		return err
	}
	defer db.Close()
	targets := &repository.MemoryTargets{}
	targets.Register(domain.Target{Instance: "watchtower", URL: "http://" + addr + "/metrics", Labels: domain.Labels{"job": "self"}})

	q := queue.New(4)
	queries := service.NewQueryService(db, 2*domain.Second)
	evaluator, err := service.NewEvaluator(queries, []domain.Rule{
		{Name: "InstanceDown", Expr: `up < 1`, For: 10 * domain.Second, Severity: "page"},
		{Name: "HighCPU", Expr: `cpu_load > 0.8`, For: 10 * domain.Second, Severity: "page"},
	})
	if err != nil {
		return err
	}
	pager := &channel.Fake{ID: "pager"}
	manager, err := service.NewManager(repository.FileOutbox{Path: filepath.Join(dir, "outbox.json")}, pager)
	if err != nil {
		return err
	}
	manager.GroupWait = 2 * domain.Second
	manager.Routes["page"] = "pager"

	var mu sync.Mutex // the evaluator is single threaded
	var scrapes float64
	api := transport.API{Queue: q, Queries: queries, Manager: manager, Now: now,
		AdminToken: "demo-admin-token", // a real system reads this from a secret store
		Alerts: func() any {
			mu.Lock()
			defer mu.Unlock()
			return map[string]any{"alerts": evaluator.States(), "pager": pager.Sent()}
		},
		Metrics: func() map[string]float64 {
			mu.Lock()
			defer mu.Unlock()
			scrapes++
			return map[string]float64{"scrapes_total": scrapes, "queue_lag": float64(q.Lag())}
		},
	}

	scraper := service.Scraper{Fetcher: transport.NewHTTPFetcher(), Queue: q}
	tick := func() {
		for _, t := range targets.List() {
			if err := scraper.Scrape(t, now()); err != nil {
				log.Print("scrape: ", err)
			}
		}
		if _, err := q.Drain(func(s domain.LabeledSample) error { return db.Append(s.Labels, s.Sample) }); err != nil {
			log.Print("ingest: ", err)
		}
		mu.Lock()
		alerts, err := evaluator.Eval(now())
		mu.Unlock()
		if err != nil {
			log.Print("rules: ", err)
		}
		manager.Receive(alerts, now())
		if err := errors.Join(manager.Flush(now()), manager.Deliver(now()), db.Compact(now())); err != nil {
			log.Print("alerting: ", err)
		}
	}
	go func() {
		for range time.Tick(2 * time.Second) {
			tick()
		}
	}()
	log.Printf("watchtower on http://%s", addr)
	return (&http.Server{Addr: addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}
