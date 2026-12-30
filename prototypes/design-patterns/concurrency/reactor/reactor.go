//go:build unix

package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

type event struct {
	fd                 int
	readable, writable bool
}

const maxLine = 4096

type conn struct{ in, out []byte }

// Server is a tiny Redis-like server: ONE goroutine serves every connection.
// The map needs no lock because only the loop touches it.
type Server struct {
	Addr  string
	p     *poller
	lfd   int
	conns map[int]*conn
	data  map[string]string
	stop  atomic.Bool
	done  chan struct{}
}

// Start creates a non-blocking listening socket on 127.0.0.1 and runs the loop.
func Start() (*Server, error) {
	lfd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Server, error) { syscall.Close(lfd); return nil, err }
	if err := syscall.Bind(lfd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}); err != nil {
		return fail(err)
	}
	if err := syscall.Listen(lfd, 511); err != nil {
		return fail(err)
	}
	if err := syscall.SetNonblock(lfd, true); err != nil {
		return fail(err)
	}
	sa, err := syscall.Getsockname(lfd)
	if err != nil {
		return fail(err)
	}
	p, err := newPoller()
	if err != nil {
		return fail(err)
	}
	if err := p.add(lfd); err != nil {
		p.close()
		return fail(err)
	}
	s := &Server{
		Addr: fmt.Sprintf("127.0.0.1:%d", sa.(*syscall.SockaddrInet4).Port),
		p:    p, lfd: lfd, conns: map[int]*conn{}, data: map[string]string{}, done: make(chan struct{}),
	}
	go s.loop()
	return s, nil
}

// loop is the reactor: wait for readiness, dispatch to a handler, repeat.
// Handlers must never block, or every connection stalls.
func (s *Server) loop() {
	defer close(s.done)
	defer func() {
		for fd := range s.conns {
			s.drop(fd)
		}
		syscall.Close(s.lfd)
		s.p.close()
	}()
	for !s.stop.Load() {
		events, err := s.p.wait(20 * time.Millisecond)
		if err != nil {
			return
		}
		for _, e := range events {
			if e.fd == s.lfd {
				s.accept()
				continue
			}
			if e.readable {
				s.read(e.fd)
			}
			if e.writable {
				s.flush(e.fd) // no-op if read already dropped the conn
			}
		}
	}
}

func (s *Server) Close() {
	s.stop.Store(true)
	<-s.done
}

func (s *Server) accept() {
	for { // drain the backlog; EAGAIN ends the loop
		fd, _, err := syscall.Accept(s.lfd)
		if err != nil {
			return
		}
		if syscall.SetNonblock(fd, true) != nil || s.p.add(fd) != nil {
			syscall.Close(fd)
			continue
		}
		s.conns[fd] = &conn{}
	}
}

func (s *Server) drop(fd int) {
	syscall.Close(fd)
	delete(s.conns, fd)
}

// read takes whatever bytes are available. A command may arrive in pieces, so
// each connection keeps its own buffer until a newline appears.
func (s *Server) read(fd int) {
	c := s.conns[fd]
	if c == nil {
		return
	}
	var buf [1024]byte
	n, err := syscall.Read(fd, buf[:])
	if err == syscall.EAGAIN || err == syscall.EINTR {
		return
	}
	if n <= 0 {
		s.drop(fd)
		return
	}
	c.in = append(c.in, buf[:n]...)
	for {
		line, rest, found := bytes.Cut(c.in, []byte("\n"))
		if !found {
			break
		}
		c.out = append(c.out, s.handle(string(line))+"\n"...)
		c.in = rest
	}
	if len(c.in) > maxLine || len(c.out) > 1<<20 { // abusive or too slow a client
		s.drop(fd)
		return
	}
	s.flush(fd)
}

// flush writes as much as the socket accepts and asks to be woken for the rest.
func (s *Server) flush(fd int) {
	c := s.conns[fd]
	if c == nil {
		return
	}
	for len(c.out) > 0 {
		n, err := syscall.Write(fd, c.out)
		if err == syscall.EAGAIN || err == syscall.EINTR {
			break
		}
		if err != nil {
			s.drop(fd)
			return
		}
		c.out = c.out[n:]
	}
	s.p.wantWrite(fd, len(c.out) > 0)
}

func (s *Server) handle(line string) string {
	f := strings.Fields(line)
	switch {
	case len(f) == 3 && f[0] == "SET":
		s.data[f[1]] = f[2]
		return "OK"
	case len(f) == 2 && f[0] == "GET":
		return s.data[f[1]]
	case len(f) == 2 && f[0] == "INCR":
		n, _ := strconv.Atoi(s.data[f[1]])
		s.data[f[1]] = strconv.Itoa(n + 1)
		return s.data[f[1]]
	case len(f) == 1 && f[0] == "SLOW":
		time.Sleep(100 * time.Millisecond) // the cardinal sin: blocking the loop
		return "OK"
	}
	return "ERR unknown command"
}
