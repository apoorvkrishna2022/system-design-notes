// Command 05-consistent-hashing is "RingRouter", a small cache-cluster router
// in the spirit of the client-side routing that memcached clients do (ketama).
//
// go run ./05-consistent-hashing          narrated demo
// go run ./05-consistent-hashing -serve   HTTP server on 127.0.0.1:8005
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"prototypes/05-consistent-hashing/internal/demo"
	"prototypes/05-consistent-hashing/internal/hashring"
	"prototypes/05-consistent-hashing/internal/repository"
	"prototypes/05-consistent-hashing/internal/service"
	"prototypes/05-consistent-hashing/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8005", "listen address for -serve")
	flag.Parse()

	if !*serve {
		demo.Run(os.Stdout)
		return
	}
	cluster := service.NewCluster(hashring.NewRing(100, nil), 10_000,
		repository.NewLRUCache, repository.NewDatabase())
	for i := range 3 {
		cluster.AddNode("cache-"+strconv.Itoa(i), 1)
	}
	fmt.Printf("RingRouter listening on http://%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(cluster)))
}
