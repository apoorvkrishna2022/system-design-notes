// Command 19-message-queue is "conveyor", a teaching-size Kafka-like log broker.
// This file only wires the layers together.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"prototypes/19-message-queue/internal/demo"
	"prototypes/19-message-queue/internal/repository"
	"prototypes/19-message-queue/internal/service"
	"prototypes/19-message-queue/internal/transport"
)

func main() {
	serve := flag.Bool("serve", false, "run the HTTP and TCP servers instead of the demo")
	addr := flag.String("addr", "127.0.0.1:8019", "HTTP listen address")
	tcp := flag.String("tcp", "127.0.0.1:9019", "binary protocol listen address")
	flag.Parse()

	dir, err := os.MkdirTemp("", "conveyor-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if *serve {
		err = runServer(dir, *addr, *tcp)
	} else {
		err = demo.Run(os.Stdout, dir)
	}
	if err != nil {
		os.RemoveAll(dir)
		log.Fatal(err)
	}
}

func runServer(dir, addr, tcpAddr string) error {
	logs := func(broker int, topic string, partition int) (repository.PartitionLog, error) {
		path := filepath.Join(dir, fmt.Sprintf("broker-%d", broker), fmt.Sprintf("%s-%d", topic, partition))
		return repository.OpenFileLog(path, 1<<20, false)
	}
	cluster := service.NewCluster(logs, service.Config{Brokers: 3, MinISR: 2})
	defer cluster.Close()
	if err := cluster.CreateTopic("orders", 3, 3); err != nil {
		return err
	}
	topic, err := service.NewOffsetsTopic(cluster)
	if err != nil {
		return err
	}
	offsets, err := repository.NewTopicOffsets(topic)
	if err != nil {
		return err
	}
	coordinator := service.NewCoordinator(cluster, offsets)
	coordinator.Timeout = 30 * time.Second // humans type slowly

	ln, err := net.Listen("tcp", tcpAddr)
	if err != nil {
		return err
	}
	defer ln.Close()
	go transport.ServeTCP(ln, cluster)
	go func() {
		for range time.Tick(50 * time.Millisecond) {
			cluster.Tick() // follower fetch loops
		}
	}()
	log.Printf("HTTP on http://%s, binary protocol on %s, data in %s", addr, tcpAddr, dir)
	srv := &http.Server{Addr: addr, Handler: transport.NewHandler(cluster, coordinator), ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
