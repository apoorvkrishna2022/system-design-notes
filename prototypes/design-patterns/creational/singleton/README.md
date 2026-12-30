# Singleton

Run from `prototypes/`: `go run ./design-patterns/creational/singleton` and `go test -race ./design-patterns/creational/singleton/...`

## Problem
Config, a metrics registry or a driver table should be loaded once per process. `if x == nil { x = load() }` runs `load` many times under concurrency.

```
racy:  G1 check(nil) G2 check(nil)  G1 load  G2 load      -> 2 instances
once:  G1 lock, load, done=true     G2 waits, sees done   -> 1 instance
```

## When to use
Truly process-wide, effectively immutable resources.

## When NOT to use / common criticism
It is a global variable with nicer manners: hidden dependencies, awkward tests, state shared between test cases ([refactoring.guru](https://refactoring.guru/design-patterns/singleton) lists these cons). "One per process" is not "one per cluster".

## Idiomatic Go alternative
`sync.OnceValue` / `OnceValues`, or create one instance in `main` and [inject it](../dependency-injection).

## In real systems and the Go standard library
`sync.OnceValue` ([sync docs](https://pkg.go.dev/sync)); `http.DefaultClient` and `http.DefaultServeMux` are shared defaults, not enforced singletons ([net/http](https://pkg.go.dev/net/http)). The one-per-key variant (multiton) is in [lazy-initialization](../lazy-initialization).

## Try to break it
In `Once.Do`, set `done` before calling `f` and reason about what the second goroutine sees. The racy version has no data race (atomic pointer): `-race` does not find logic races.
