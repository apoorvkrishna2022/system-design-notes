// RoadWeaver is a teaching prototype of maps and navigation (chapter 18). This
// file only wires things together.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"prototypes/18-maps-navigation/internal/demo"
	"prototypes/18-maps-navigation/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8018", "listen address")
	flag.Parse()
	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, err := os.MkdirTemp("", "roadweaver")
	if err != nil {
		log.Fatal(err)
	}
	app, err := demo.Build(dir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("RoadWeaver on http://%s (routing tiles in %s)", *addr, dir)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(app.Services)))
}
