// Command 15-file-sync is a miniature Drive/Dropbox-style sync service.
// This file is wiring only: repositories -> services -> handler or demo.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/15-file-sync/internal/chunker"
	"prototypes/15-file-sync/internal/demo"
	"prototypes/15-file-sync/internal/notify"
	"prototypes/15-file-sync/internal/repository"
	"prototypes/15-file-sync/internal/service"
	"prototypes/15-file-sync/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8015", "listen address with -serve")
	flag.Parse()

	dir, err := os.MkdirTemp("", "filesync-*")
	if err != nil {
		log.Fatal(err)
	}
	wal := filepath.Join(dir, "metadata.wal")
	meta, err := repository.OpenJournaled(wal)
	if err != nil {
		log.Fatal(err)
	}
	master := make([]byte, 32)
	rand.Read(master)
	blocks := service.BlockServer{Repo: repository.Tiered{Dir: filepath.Join(dir, "blocks")}, Master: master}
	srv := service.New(meta, blocks, notify.NewHub())
	// The chapter uses 4 MB blocks; 4 KB here so small files show the effect.
	splitter := chunker.ContentDefined{Min: 1 << 10, Max: 16 << 10, Bits: 12}

	if *serve {
		fmt.Printf("file sync on http://%s (data in %s)\n", *addr, dir)
		h := &http.Server{Addr: *addr, Handler: transport.Handler(srv, splitter), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(h.ListenAndServe())
	}
	defer os.RemoveAll(dir)
	if err := demo.Run(srv, splitter, dir, wal); err != nil {
		log.Fatal(err)
	}
}
