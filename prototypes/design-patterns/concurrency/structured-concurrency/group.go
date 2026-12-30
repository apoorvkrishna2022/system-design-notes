package main

import (
	"context"
	"fmt"
	"sync"
)

// Group is a minimal errgroup: child goroutines belong to a scope, the scope
// does not end until all have ended, the first error cancels the siblings,
// and that error reaches the parent.
type Group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelFunc
	slots  chan struct{}
}

// WithContext limits the group to limit goroutines at a time (0 = no limit).
func WithContext(ctx context.Context, limit int) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	g := &Group{cancel: cancel}
	if limit > 0 {
		g.slots = make(chan struct{}, limit)
	}
	return g, ctx
}

func (g *Group) Go(fn func() error) {
	if g.slots != nil {
		g.slots <- struct{}{} // blocks the parent: that is the backpressure
	}
	g.wg.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				g.fail(fmt.Errorf("panic: %v", r))
			}
			if g.slots != nil {
				<-g.slots
			}
		}()
		if err := fn(); err != nil {
			g.fail(err)
		}
	})
}

func (g *Group) fail(err error) {
	g.once.Do(func() { g.err = err; g.cancel() })
}

// Wait blocks until every child has returned, then reports the first error.
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}
