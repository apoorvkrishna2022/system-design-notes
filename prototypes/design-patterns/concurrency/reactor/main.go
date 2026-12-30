//go:build unix

// Command reactor: a single-threaded key-value server on kqueue/epoll.
package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
	"sync"
	"time"
)

func call(c net.Conn, r *bufio.Reader, cmd string) string {
	c.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintln(c, cmd)
	s, err := r.ReadString('\n')
	if err != nil {
		return err.Error()
	}
	return s[:len(s)-1]
}

// perConnGoroutines measures the other design: one blocked goroutine per client.
func perConnGoroutines(n int) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	var handlers sync.WaitGroup
	accepted := make(chan struct{}, n)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			handlers.Go(func() { defer c.Close(); c.Read(make([]byte, 1)) })
			accepted <- struct{}{}
		}
	}()
	before := runtime.NumGoroutine()
	var clients []net.Conn
	for range n {
		c, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			panic(err)
		}
		clients = append(clients, c)
		<-accepted
	}
	extra := runtime.NumGoroutine() - before
	for _, c := range clients {
		c.Close()
	}
	l.Close()
	handlers.Wait()
	return extra
}

func main() {
	const n = 100
	fmt.Printf("WITHOUT: goroutine per connection, %d idle clients -> %d extra goroutines\n", n, perConnGoroutines(n))

	s, err := Start()
	if err != nil {
		panic(err)
	}
	defer s.Close()
	time.Sleep(20 * time.Millisecond)
	before := runtime.NumGoroutine()
	var conns []net.Conn
	var readers []*bufio.Reader
	for range n {
		c, err := net.Dial("tcp", s.Addr)
		if err != nil {
			panic(err)
		}
		defer c.Close()
		conns, readers = append(conns, c), append(readers, bufio.NewReader(c))
	}
	for i := range conns {
		call(conns[i], readers[i], "INCR visits")
	}
	fmt.Printf("WITH:    reactor,                  %d clients      -> %d extra goroutines, visits=%s\n",
		n, runtime.NumGoroutine()-before, call(conns[0], readers[0], "GET visits"))

	start := time.Now()
	call(conns[1], readers[1], "GET visits")
	fmt.Println("GET on a free loop:           ", time.Since(start).Round(time.Microsecond))
	fmt.Fprintln(conns[0], "SLOW")
	time.Sleep(5 * time.Millisecond)
	start = time.Now()
	call(conns[1], readers[1], "GET visits")
	fmt.Println("GET while another runs SLOW:  ", time.Since(start).Round(time.Millisecond), "(one blocking handler stalls everyone)")
}
