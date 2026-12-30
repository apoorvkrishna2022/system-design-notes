// WhereAbout is a teaching prototype of "nearby friends" (chapter 17). This
// file only wires things together.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"prototypes/17-nearby-friends/internal/clock"
	"prototypes/17-nearby-friends/internal/demo"
	"prototypes/17-nearby-friends/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8017", "listen address")
	flag.Parse()
	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, err := os.MkdirTemp("", "whereabout")
	if err != nil {
		log.Fatal(err)
	}
	app, err := demo.Build(dir, &clock.Clock{})
	if err != nil {
		log.Fatal(err)
	}
	go func() { // the heartbeat timer of service discovery
		for range time.Tick(time.Second) {
			app.Bus.Heartbeat()
		}
	}()
	log.Printf("WhereAbout on http://%s (history in %s)", *addr, dir)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(app.Deployment, app.Bus)))
}
