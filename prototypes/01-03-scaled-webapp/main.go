// Command 01-03-scaled-webapp grows a tiny microblog from one server to a
// sharded, replicated, multi-data-center deployment (chapters 1-3).
//
// This file only wires things together; see README.md for the layout.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"prototypes/01-03-scaled-webapp/internal/capacity"
	"prototypes/01-03-scaled-webapp/internal/demo"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/edge"
	"prototypes/01-03-scaled-webapp/internal/lru"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/queue"
	"prototypes/01-03-scaled-webapp/internal/repository"
	"prototypes/01-03-scaled-webapp/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "start the HTTP server instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8001", "listen address for -serve")
	estimate := flag.Bool("estimate", false, "run only the capacity estimator")
	in := capacity.TwitterExample()
	flag.Float64Var(&in.MAU, "mau", in.MAU, "monthly active users")
	flag.Float64Var(&in.DAURatio, "dau", in.DAURatio, "fraction of MAU active daily")
	flag.Float64Var(&in.WritesPerUser, "writes", in.WritesPerUser, "posts per user per day")
	flag.Float64Var(&in.ReadsPerUser, "reads", in.ReadsPerUser, "reads per user per day")
	flag.Float64Var(&in.MediaRatio, "media", in.MediaRatio, "fraction of posts with media")
	flag.Float64Var(&in.MediaBytes, "media-bytes", in.MediaBytes, "bytes per media file")
	flag.Float64Var(&in.Years, "years", in.Years, "retention in years")
	flag.Float64Var(&in.PeakFactor, "peak", in.PeakFactor, "peak / average")
	flag.Float64Var(&in.Replicas, "copies", in.Replicas, "copies of stored data")
	flag.Float64Var(&in.ServerQPS, "server-qps", in.ServerQPS, "QPS one web server handles")
	flag.Parse()

	var err error
	switch {
	case *estimate:
		capacity.PrintEstimate(os.Stdout, in)
		capacity.PrintReference(os.Stdout)
	case *serve:
		err = runServer(*addr)
	default:
		err = demo.Run(os.Stdout)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func runServer(addr string) error {
	h, closeFn, err := newApp()
	if err != nil {
		return err
	}
	defer closeFn()
	fmt.Println("Perch listening on http://" + addr)
	return (&http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}

// newApp builds the fullest deployment: repositories, then the services on
// three web nodes, then the HTTP handler.
func newApp() (http.Handler, func(), error) {
	dir, err := os.MkdirTemp("", "perch-serve-*")
	if err != nil {
		return nil, nil, err
	}
	// Repositories: primary + 2 replicas with a long lag that is easy to see.
	posts, err := repository.NewCluster(dir, "main", 2, 500*time.Millisecond)
	if err != nil {
		return nil, nil, err
	}
	posts.Seed(demo.SeedPosts())

	cache := lru.New[[]domain.Post](100, 30*time.Second)
	jobs := queue.New(time.Second, 3)
	stack := demo.NewStack(demo.Options{Webs: 3, Stateless: true, Posts: posts, Cache: cache, Queue: jobs})

	stop := make(chan struct{})
	var thumbs atomic.Int64
	go jobs.Worker(stop, func(queue.Message) bool { time.Sleep(machine.Thumbnail); thumbs.Add(1); return true })
	cdn := edge.NewCDN(30*time.Second, func(string) string { return "body { font-family: sans-serif }" })

	handler := transport.NewHTTP(stack.LB, transport.Admin{
		Static:   cdn.Get,
		Failover: posts.Failover,
		KillWeb: func(name string) bool {
			for _, n := range stack.Nodes {
				if n.Name == name {
					n.Kill()
					return true
				}
			}
			return false
		},
		Stats: func(w io.Writer) {
			pending, dead := jobs.Depth()
			cs := cache.Stats()
			p := posts.Primary()
			fmt.Fprintf(w, "primary %s lsn %d\ncache hits %d misses %d\nqueue pending %d dead %d thumbnails %d\n",
				p.Name, p.LSN(), cs.Hits, cs.Misses, pending, dead, thumbs.Load())
		},
	})
	return handler, func() { close(stop); posts.Close(); os.RemoveAll(dir) }, nil
}
