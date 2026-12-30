// Command 24-object-storage is a miniature S3-like object store.
// This file is wiring only: repositories -> services -> handler or demo.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/24-object-storage/internal/cluster"
	"prototypes/24-object-storage/internal/demo"
	"prototypes/24-object-storage/internal/hashring"
	"prototypes/24-object-storage/internal/repository"
	"prototypes/24-object-storage/internal/service"
	"prototypes/24-object-storage/internal/transport"
)

func build(dir string, engine demo.Engine) (*service.Objects, *repository.ShardedObjects, error) {
	nodes, err := cluster.New(6, 3, func(id string) (repository.BlobRepository, error) {
		return engine(filepath.Join(dir, id))
	})
	if err != nil {
		return nil, nil, err
	}
	objects := repository.NewShardedObjects(8, hashring.Hash)
	data := service.NewDataStore(nodes, repository.NewPlacements())
	return service.NewObjects(repository.NewBuckets(), objects, repository.NewUploads(), data), objects, nil
}

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8024", "listen address with -serve")
	flag.Parse()

	dir, err := os.MkdirTemp("", "objstore-*")
	if err != nil {
		log.Fatal(err)
	}
	if *serve {
		s, _, err := build(dir, demo.Packed(4<<20))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("object store on http://%s (data in %s)\n", *addr, dir)
		srv := &http.Server{Addr: *addr, Handler: transport.Handler(s), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}
	defer os.RemoveAll(dir)
	if err := demo.Run(dir, build); err != nil {
		log.Fatal(err)
	}
}
