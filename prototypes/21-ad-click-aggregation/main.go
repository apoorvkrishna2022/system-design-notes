// Command 21-ad-click-aggregation is "tallyflow", a teaching-size stream
// aggregation pipeline for ad clicks. This file only wires layers.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"prototypes/21-ad-click-aggregation/internal/demo"
	"prototypes/21-ad-click-aggregation/internal/domain"
	"prototypes/21-ad-click-aggregation/internal/repository"
	"prototypes/21-ad-click-aggregation/internal/service"
	"prototypes/21-ad-click-aggregation/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8021", "HTTP listen address")
	flag.Parse()

	dir, err := os.MkdirTemp("", "tallyflow-*")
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

func runServer(dir, addr string) error {
	raw, err := repository.OpenFileRawStore(filepath.Join(dir, "raw.jsonl"))
	if err != nil {
		return err
	}
	defer raw.Close()
	store, err := repository.OpenAtomicStore(filepath.Join(dir, "commits"))
	if err != nil {
		return err
	}
	defer store.Close()
	events := repository.NewMemoryEventLog(3)
	mapper := &service.Mapper{Log: events, Raw: raw}
	var mu sync.Mutex // the mapper is single threaded

	// Windows are 1 minute of event time and wait 5s for stragglers. A click
	// for an already published window is applied as a correction.
	cfg := service.Config{WatermarkDelay: 5 * domain.Second, AllowedLateness: 10 * domain.Minute}
	for p := range events.Partitions() {
		a, err := service.NewAggregator(p, events, store, cfg)
		if err != nil {
			return err
		}
		go func() {
			for range time.Tick(200 * time.Millisecond) {
				n, err := a.Step(1000)
				if err == nil && n == 0 {
					err = a.Idle(time.Now().UnixMilli())
				}
				if err != nil {
					log.Fatal("aggregator: ", err) // restart resumes from the checkpoint
				}
			}
		}()
	}
	api := transport.API{Query: service.Query{Store: store}, Ingest: func(c domain.Click) error {
		mu.Lock()
		defer mu.Unlock()
		return mapper.Ingest(c)
	}}
	log.Printf("tallyflow on http://%s", addr)
	return (&http.Server{Addr: addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}
