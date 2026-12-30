// Command 11-news-feed is a teaching news feed (chapter 11). This file only
// wires things together.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"prototypes/11-news-feed/internal/demo"
	"prototypes/11-news-feed/internal/service"
	"prototypes/11-news-feed/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8011", "listen address for -serve")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	key := make([]byte, 32)
	rand.Read(key)
	world := demo.NewWorld(demo.DefaultConfig(service.Hybrid))
	demo.Populate(world, 2000, 10, 1)
	for i := range 50 {
		world.Feed.Publish(demo.User(i), fmt.Sprintf("seed post %d", i))
	}
	world.Feed.Publish(demo.Celebrity(0), "a post from a very popular account")
	fmt.Printf("listening on http://%s  (users user0..user1999, star0)\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, transport.Handler(world.Feed, transport.Tokens{Key: key})))
}
