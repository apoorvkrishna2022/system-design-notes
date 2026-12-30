package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// App is an HTTP API plus a background worker, the usual shape of a service.
type App struct {
	URL     string
	srv     *http.Server
	jobs    chan string
	Sent    atomic.Int64 // receipts actually delivered
	workers sync.WaitGroup
	cancel  context.CancelFunc // cancels every request context and the worker
	ctx     context.Context
	Started chan struct{} // one signal per request that began work
}

func StartApp() (*App, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	a := &App{URL: "http://" + l.Addr().String(), jobs: make(chan string, 100), Started: make(chan struct{}, 100)}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.srv = &http.Server{
		Handler:     http.HandlerFunc(a.checkout),
		BaseContext: func(net.Listener) context.Context { return a.ctx },
	}
	go func() {
		if err := a.srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("serve:", err)
		}
	}()
	a.workers.Go(a.sendReceipts)
	return a, nil
}

func (a *App) checkout(w http.ResponseWriter, r *http.Request) {
	a.Started <- struct{}{}
	// Pass r.Context() to every slow call so abandoned work stops.
	select {
	case <-time.After(100 * time.Millisecond): // charging the card
	case <-r.Context().Done():
		return
	}
	a.jobs <- r.URL.Path
	io.WriteString(w, "paid")
}

func (a *App) sendReceipts() {
	for {
		select {
		case <-a.ctx.Done():
			return
		case _, ok := <-a.jobs:
			if !ok {
				return // closed and fully drained
			}
			time.Sleep(5 * time.Millisecond)
			a.Sent.Add(1)
		}
	}
}

// Kill is what happens with no shutdown handling: connections are cut and
// queued work is thrown away.
func (a *App) Kill() {
	a.cancel()
	a.srv.Close()
	a.workers.Wait()
}

// Shutdown goes from the outside in: stop accepting, finish in-flight
// requests, then drain the queue they feed. ctx bounds the whole thing.
func (a *App) Shutdown(ctx context.Context) error {
	defer a.cancel()
	if err := a.srv.Shutdown(ctx); err != nil {
		a.cancel() // out of time: tell stragglers to stop
		a.srv.Close()
		return err // jobs is left open: a straggler may still send to it
	}
	close(a.jobs) // safe: no handler is running any more
	drained := make(chan struct{})
	go func() { a.workers.Wait(); close(drained) }()
	select {
	case <-drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
