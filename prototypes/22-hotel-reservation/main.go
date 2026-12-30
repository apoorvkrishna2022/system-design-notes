// Command 22-hotel-reservation is a teaching prototype of a hotel chain's
// reservation system (chapter 22). See README.md. This file only wires the
// layers together: repositories -> services -> handlers.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/22-hotel-reservation/internal/demo"
	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/lru"
	"prototypes/22-hotel-reservation/internal/repository"
	"prototypes/22-hotel-reservation/internal/service"
	"prototypes/22-hotel-reservation/internal/transport"
	"prototypes/22-hotel-reservation/internal/txdb"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP API instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8022", "listen address for -serve")
	flag.Parse()
	dir, err := os.MkdirTemp("", "hotel-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if !*serve {
		if err := demo.Run(dir); err != nil {
			log.Fatal(err)
		}
		return
	}
	db, _, err := txdb.Open(filepath.Join(dir, "hotel.wal"), true)
	if err != nil {
		log.Fatal(err)
	}
	handler, _, err := build(db)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on http://%s (WAL in %s)", *addr, dir)
	log.Fatal((&http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

// build assembles the server and seeds one hotel with 30 days of inventory.
func build(db *txdb.DB) (http.Handler, *repository.CacheSyncer, error) {
	db.AddCheck(repository.RoomCountCheck)
	store := repository.TxStore{DB: db}
	cache := lru.New(10_000, time.Minute)
	syncer := repository.StartCacheSyncer(db.Log, cache, 100*time.Millisecond)

	reservations := service.NewReservations(store, service.NewPayments(repository.NewMemoryPayments()), service.Optimistic{})
	availability := service.NewAvailability(cache, reservations)

	hotels := repository.Hotels{"245": domain.Hotel{ID: "245", Name: "Harbour View Lodge", RoomTypes: []string{"king", "twin"}}}
	nights, err := domain.Nights(time.Now().Format(time.DateOnly), time.Now().AddDate(0, 0, 30).Format(time.DateOnly))
	if err != nil {
		return nil, nil, err
	}
	for _, rt := range hotels["245"].RoomTypes {
		if err := reservations.Prepopulate("245", rt, 10, 10, nights); err != nil {
			return nil, nil, err
		}
	}
	return transport.NewHandler(reservations, availability, hotels), syncer, nil
}
