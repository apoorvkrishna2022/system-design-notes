// Command health-check shows a load balancer ejecting and readmitting a server.
package main

import (
	"errors"
	"fmt"
)

type server struct{ up, dbUp bool }

// liveness: "is the process working?" A failure means restart it.
func (s *server) liveness() error {
	if !s.up {
		return errors.New("no response")
	}
	return nil
}

// readiness: "should it get traffic now?" A failure means route elsewhere.
func (s *server) readiness() error {
	if err := s.liveness(); err != nil {
		return err
	}
	if !s.dbUp {
		return errors.New("database pool not connected")
	}
	return nil
}

func traffic(lb *Balancer, servers map[string]*server) {
	failed := 0
	for range 30 {
		b, err := lb.Pick()
		if err != nil || servers[b.Name].readiness() != nil {
			failed++
		}
	}
	fmt.Printf("  30 requests, %d failed\n", failed)
}

func main() {
	servers := map[string]*server{}
	var backends []*Backend
	for _, name := range []string{"app-1", "app-2", "app-3"} {
		s := &server{up: true, dbUp: true}
		servers[name] = s
		backends = append(backends, &Backend{Name: name, Probe: s.readiness})
	}
	lb := NewBalancer(3, 2, backends...)

	servers["app-2"].up = false
	fmt.Println("== app-2 crashes; WITHOUT health checks ==")
	traffic(lb, servers)

	fmt.Println("\n== WITH health checks (eject after 3 failures) ==")
	for i := range 3 {
		lb.CheckOnce()
		fmt.Printf("  after check %d:", i+1)
		traffic(lb, servers)
	}

	servers["app-2"].up = true
	fmt.Println("\n== app-2 returns (readmit after 2 passes) ==")
	lb.CheckOnce()
	lb.CheckOnce()
	traffic(lb, servers)
	fmt.Println("  app-2 liveness:", servers["app-2"].liveness())

	fmt.Println("\n== shared database fails: every readiness check fails ==")
	for _, s := range servers {
		s.dbUp = false
	}
	for range 3 {
		lb.CheckOnce()
	}
	b, err := lb.Pick()
	fmt.Printf("  balancer fails open: picked %s err=%v (cached pages can still be served)\n", b.Name, err)
	fmt.Println("  liveness still ok:", servers[b.Name].liveness() == nil, "(restarting would not fix the database)")
}
