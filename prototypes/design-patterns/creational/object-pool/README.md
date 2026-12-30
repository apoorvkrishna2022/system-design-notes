# Object pool

Run from `prototypes/`: `go run ./design-patterns/creational/object-pool` and `go test -race ./design-patterns/creational/object-pool/...`

## Problem
Database connections are expensive to open and the server caps how many exist. Dialing per request fails under a burst.

```
request -> Acquire -> [slot semaphore: size N] -> idle stack --reuse--> Conn
                                             \--empty--> dial
Release -> reset (dirty) | destroy (broken) | reject (double release)
```

## When to use
Objects that are costly to create, limited in number, and safe to reuse after a reset: DB and HTTP connections, workers.

## When NOT to use / common criticism
Cheap objects (the allocator and GC do better). Pools bring leaks, stale objects, leftover state and sizing decisions. This one omits idle timeouts, max lifetime and health pings.

## Idiomatic Go alternative
A buffered `chan *Conn` for a fixed set; `database/sql` and `http.Transport` already pool for you. `sync.Pool` is a different tool: a GC-pressure cache whose items may vanish at any time ([docs](https://pkg.go.dev/sync)), unsuitable for connections.

## In real systems and the Go standard library
`sql.DB` is a pool handle with `SetMaxOpenConns` and `Stats` ([docs](https://pkg.go.dev/database/sql)); `http.Transport` reuses keep-alive connections ([docs](https://pkg.go.dev/net/http)). PgBouncer is a well-known external pooler.

## Try to break it
Delete the `<-p.slots` on dial failure and run the tests. Set pool size above the server limit.\n\nReading order: `db.go`, `pool.go`, `main.go`.
