# Lazy initialization (and multiton)

Run from `prototypes/`: `go run ./design-patterns/creational/lazy-initialization` and `go test -race ./design-patterns/creational/lazy-initialization/...`

## Problem
A multi-tenant service should not open 200 tenant clients at boot when 3 get traffic. But concurrent first requests must not open duplicates.

```
Get("acme") -- first caller: entry{ready} -> open() -> close(ready)
Get("acme") -- others: wait on ready, share the result
Get("x")    -- different key, not blocked
```

## When to use
Expensive resources that may never be needed; one instance per key.

## When NOT to use / common criticism
Moves latency and failures from startup to the first request (health checks may pass while config is broken). The map only grows: real systems need eviction. Deciding whether to cache errors is subtle.

## Idiomatic Go alternative
`sync.OnceValue` for a single value. `golang.org/x/sync/singleflight` (not stdlib) solves the in-flight sharing part.

## In real systems and the Go standard library
`sync.OnceValue` ([docs](https://pkg.go.dev/sync)); `database/sql` opens connections as needed rather than all up front.

## Try to break it
Remove the `delete` on error: the flaky tenant stays broken until restart.
