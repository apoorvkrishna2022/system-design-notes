package main

import (
	"context"
	"errors"
	"sync"
)

var ErrDraining = errors.New("shutting down: send this job elsewhere")

// Server processes jobs in the background.
type Server struct {
	mu       sync.Mutex
	draining bool
	inFlight sync.WaitGroup
	kill     context.CancelFunc
	ctx      context.Context
}

func NewServer() *Server {
	s := &Server{}
	s.ctx, s.kill = context.WithCancel(context.Background())
	return s
}

// Submit accepts a job. job must watch ctx so a forced stop can interrupt it.
func (s *Server) Submit(job func(context.Context)) error {
	s.mu.Lock()
	defer s.mu.Unlock() // Add must not race with Wait in Shutdown
	if s.draining {
		return ErrDraining
	}
	s.inFlight.Add(1)
	go func() {
		defer s.inFlight.Done()
		job(s.ctx)
	}()
	return nil
}

// Ready is what the readiness probe reports.
func (s *Server) Ready() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.draining
}

// Kill cancels everything at once: the "without" case.
func (s *Server) Kill() {
	s.mu.Lock()
	s.draining = true
	s.mu.Unlock()
	s.kill()
	s.inFlight.Wait()
}

// Shutdown stops intake, waits for running jobs, and only if ctx expires
// cancels what is left.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.draining = true
	s.mu.Unlock()

	done := make(chan struct{})
	go func() { s.inFlight.Wait(); close(done) }()
	select {
	case <-done:
		s.kill()
		return nil
	case <-ctx.Done():
		s.kill()
		<-done
		return ctx.Err()
	}
}
