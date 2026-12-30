// Command 06-kv-store is "QuorumKV", a leaderless, replicated key-value store
// in the style of Amazon's Dynamo paper, with a Cassandra-like storage engine.
//
// go run ./06-kv-store          narrated demo
// go run ./06-kv-store -serve   HTTP server on 127.0.0.1:8006
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"prototypes/06-kv-store/internal/demo"
	"prototypes/06-kv-store/internal/domain"
	"prototypes/06-kv-store/internal/repository"
	"prototypes/06-kv-store/internal/repository/lsm"
	"prototypes/06-kv-store/internal/service"
	"prototypes/06-kv-store/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8006", "listen address for -serve")
	n := flag.Int("n", 3, "replicas per key")
	w := flag.Int("w", 2, "write quorum")
	r := flag.Int("r", 2, "read quorum")
	sloppy := flag.Bool("sloppy", true, "sloppy quorum with hinted handoff")
	flag.Parse()

	if !*serve {
		if err := demo.Run(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *w < 1 || *r < 1 || *w > *n || *r > *n || *n > 6 {
		log.Fatal("need 1 <= w,r <= n <= 6")
	}
	dir, err := os.MkdirTemp("", "quorumkv")
	if err != nil {
		log.Fatal(err)
	}
	cluster := service.NewCluster(repository.NewDurableStore(dir, lsm.Options{}),
		domain.Quorum{N: *n, W: *w, R: *r, Sloppy: *sloppy, Repair: true})
	for i := range 6 {
		if err := cluster.AddNode(fmt.Sprintf("n%d", i+1), fmt.Sprintf("dc%d", i%3+1)); err != nil {
			log.Fatal(err)
		}
	}
	go func() {
		for range time.Tick(200 * time.Millisecond) {
			if err := cluster.Tick(); err != nil {
				log.Print(err)
			}
		}
	}()
	fmt.Printf("QuorumKV (6 nodes, N=%d W=%d R=%d) on http://%s, data in %s\n", *n, *w, *r, *addr, dir)
	log.Fatal(http.ListenAndServe(*addr, transport.NewHandler(cluster)))
}
