// PinDrop is a teaching prototype of a proximity service (chapter 16). This
// file only wires repositories -> services -> handlers.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"prototypes/16-proximity-service/internal/demo"
	"prototypes/16-proximity-service/internal/repository"
	"prototypes/16-proximity-service/internal/service"
	"prototypes/16-proximity-service/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8016", "listen address")
	n := flag.Int("n", 100000, "number of generated businesses")
	flag.Parse()
	if !*serve {
		demo.Run(os.Stdout, max(*n, 1000))
		return
	}
	repo := repository.NewMemoryBusinesses()
	demo.Seed(repo, *n)
	lbs := service.NewLBS(repo, repository.NewGeohashIndex(), repository.NewQuadtreeIndex())
	lbs.Sync()
	log.Printf("PinDrop listening on http://%s with %d businesses", *addr, *n)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(lbs, service.NewBusinesses(repo))))
}
