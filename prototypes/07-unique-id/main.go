// Command 07-unique-id is "Mintline", an ID-generation service that implements
// Snowflake-style 64-bit IDs next to the alternatives from the chapter.
//
// go run ./07-unique-id          narrated demo
// go run ./07-unique-id -serve   HTTP server on 127.0.0.1:8007
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/demo"
	"prototypes/07-unique-id/internal/repository"
	"prototypes/07-unique-id/internal/service"
	"prototypes/07-unique-id/internal/transport"
	"prototypes/07-unique-id/internal/uuid"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8007", "listen address for -serve")
	dc := flag.Int("dc", 1, "datacenter id (0-31)")
	machine := flag.Int("machine", 1, "machine id (0-31)")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("mintline-%d-%d", *dc, *machine))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	wall := &clock.System{}
	gen, err := service.NewGenerator(*dc, *machine, wall, service.Wait,
		repository.NewFileHighWater(filepath.Join(dir, "timestamp")))
	if err != nil {
		log.Fatal(err)
	}
	tickets, err := service.NewTicketServer(repository.NewFileHighWater(filepath.Join(dir, "tickets")), 1, 1)
	if err != nil {
		log.Fatal(err)
	}
	h := transport.NewHandler(transport.Deps{Generator: gen, Tickets: tickets, UUIDv7: uuid.NewV7(wall), Skew: wall.Skew})
	fmt.Printf("Mintline listening on http://%s (dc=%d machine=%d, state in %s)\n", *addr, *dc, *machine, dir)
	log.Fatal(http.ListenAndServe(*addr, h))
}
