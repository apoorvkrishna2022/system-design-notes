package main

import (
	"errors"
	"sync"
	"time"
)

// Server stands in for a database: handshakes are slow and it refuses more
// than MaxConns connections, like max_connections in PostgreSQL.
type Server struct {
	MaxConns  int
	Handshake time.Duration

	mu          sync.Mutex
	open, dials int
}

var ErrTooMany = errors.New("server: too many connections")

type Conn struct {
	s            *Server
	InTx, Broken bool // session state that must not leak to the next user
}

func (s *Server) Dial() (*Conn, error) {
	s.mu.Lock()
	if s.open >= s.MaxConns {
		s.mu.Unlock()
		return nil, ErrTooMany
	}
	s.open++
	s.dials++
	s.mu.Unlock()
	time.Sleep(s.Handshake)
	return &Conn{s: s}, nil
}

func (c *Conn) Close() {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	c.s.open--
}

func (c *Conn) Query() { time.Sleep(time.Millisecond) }

func (s *Server) Stats() (open, dials int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open, s.dials
}
