// Command 14-video-platform is a miniature upload -> transcode -> stream system.
// This file is wiring only: repositories -> services -> handler or demo.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"prototypes/14-video-platform/internal/dag"
	"prototypes/14-video-platform/internal/demo"
	"prototypes/14-video-platform/internal/domain"
	"prototypes/14-video-platform/internal/media"
	"prototypes/14-video-platform/internal/presign"
	"prototypes/14-video-platform/internal/repository"
	"prototypes/14-video-platform/internal/service"
	"prototypes/14-video-platform/internal/transport"
)

func build(dir string, chunkSize int) *service.Platform {
	blobs := repository.Files{Dir: dir}
	secret := make([]byte, 32)
	rand.Read(secret)
	pipeline := service.Pipeline{Blobs: blobs, PerFrame: 200 * time.Microsecond, SegFrames: 96,
		Scheduler: dag.Scheduler{Workers: 8, MaxAttempts: 4, Backoff: 10 * time.Millisecond,
			Permanent: func(err error) bool { return errors.Is(err, domain.ErrMalformed) }}}
	return service.NewPlatform(repository.NewMemoryVideos(), blobs, &repository.BlobSessions{Blobs: blobs},
		presign.Signer{Secret: secret, Now: time.Now}, pipeline, chunkSize)
}

func main() {
	serve := flag.Bool("serve", false, "run the HTTP API")
	addr := flag.String("addr", "127.0.0.1:8014", "listen address with -serve")
	sample := flag.String("sample", "", "write a sample video to this file and exit")
	flag.Parse()

	if *sample != "" {
		if err := os.WriteFile(*sample, media.Make(20, 1080, 24, 48).Encode(), 0o644); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, err := os.MkdirTemp("", "video-*")
	if err != nil {
		log.Fatal(err)
	}
	if *serve {
		fmt.Printf("video platform on http://%s (data in %s)\n", *addr, dir)
		srv := &http.Server{Addr: *addr, Handler: transport.Handler(build(dir, 64<<10)), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}
	defer os.RemoveAll(dir)
	p := build(dir, 8<<10)
	if err := demo.Run(p, transport.Handler(p)); err != nil {
		log.Fatal(err)
	}
}
