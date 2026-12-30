package main

import (
	"errors"
	"fmt"
	"sync"
)

// Request is an incoming "create charge" or "refund" API call.
type Request struct {
	Token  string
	Amount int // cents
}

var (
	ErrUnauthorized = errors.New("401 unauthorized")
	ErrRateLimited  = errors.New("429 rate limited")
	ErrInvalid      = errors.New("400 invalid amount")
	ErrFraud        = errors.New("403 blocked by fraud rule")
)

// Handler processes a request or rejects it.
type Handler func(Request) (string, error)

// Link is one step of the chain: it wraps the rest of the chain and decides
// whether to call it. Not calling next is how a link stops the request.
type Link func(next Handler) Handler

// Chain composes links so that links[0] runs first. We wrap from the last
// link backwards because each link needs its successor already built.
func Chain(final Handler, links ...Link) Handler {
	for i := len(links) - 1; i >= 0; i-- {
		final = links[i](final)
	}
	return final
}

// Authenticate rejects unknown API tokens.
func Authenticate(tokens map[string]bool) Link {
	return func(next Handler) Handler {
		return func(r Request) (string, error) {
			if !tokens[r.Token] {
				return "", ErrUnauthorized
			}
			return next(r)
		}
	}
}

// RateLimit allows max calls per token (a fixed budget; a real limiter refills).
// Not safe for concurrent use; a server would guard the map with a mutex.
func RateLimit(max int) Link {
	var mu sync.Mutex // requests arrive concurrently
	used := map[string]int{}
	return func(next Handler) Handler {
		return func(r Request) (string, error) {
			mu.Lock()
			allowed := used[r.Token] < max
			if allowed {
				used[r.Token]++
			}
			mu.Unlock() // not held while the rest of the chain runs
			if !allowed {
				return "", ErrRateLimited
			}
			return next(r)
		}
	}
}

// Validate rejects nonsense amounts.
func Validate(next Handler) Handler {
	return func(r Request) (string, error) {
		if r.Amount <= 0 {
			return "", ErrInvalid
		}
		return next(r)
	}
}

// FraudCheck blocks large amounts.
func FraudCheck(limit int) Link {
	return func(next Handler) Handler {
		return func(r Request) (string, error) {
			if r.Amount > limit {
				return "", ErrFraud
			}
			return next(r)
		}
	}
}

// Trace records which link saw the request, so the demo can show the path.
func Trace(name string, log *[]string, l Link) Link {
	return func(next Handler) Handler {
		h := l(next)
		return func(r Request) (string, error) {
			*log = append(*log, name)
			return h(r)
		}
	}
}

func charge(r Request) (string, error) { return fmt.Sprintf("charged %d cents", r.Amount), nil }
func refund(r Request) (string, error) { return fmt.Sprintf("refunded %d cents", r.Amount), nil }
