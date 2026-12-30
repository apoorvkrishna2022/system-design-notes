package main

import (
	"context"
	"errors"
)

var ErrFull = errors.New("bulkhead full")

// Bulkhead caps how many calls may be in progress at once. A buffered channel
// is a counting semaphore: sending takes a slot, receiving frees it.
type Bulkhead struct{ slots chan struct{} }

func New(n int) *Bulkhead { return &Bulkhead{slots: make(chan struct{}, n)} }

func (b *Bulkhead) InUse() int { return len(b.slots) }

// TryDo rejects immediately when there is no free slot.
func (b *Bulkhead) TryDo(op func() error) error {
	select {
	case b.slots <- struct{}{}:
	default:
		return ErrFull
	}
	defer func() { <-b.slots }()
	return op()
}

// Do waits for a slot until ctx ends.
func (b *Bulkhead) Do(ctx context.Context, op func() error) error {
	select {
	case b.slots <- struct{}{}:
	case <-ctx.Done():
		return errors.Join(ErrFull, ctx.Err())
	}
	defer func() { <-b.slots }()
	return op()
}
