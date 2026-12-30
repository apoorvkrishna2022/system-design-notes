# Dependency injection

Run from `prototypes/`: `go run ./design-patterns/creational/dependency-injection` and `go test -race ./design-patterns/creational/dependency-injection/...`

## Problem
A service that reaches for global database and mailer cannot be tested without touching them. Pass them in instead.

```
main (composition root)
  |-- MemRepo --\
  |              > NewOrderService(OrderRepo, Mailer)
  |-- Outbox  --/
```

## When to use
Anything with I/O, clocks or randomness that you want to replace in tests or per environment.

## When NOT to use / common criticism
Constructor injection is rarely the problem; DI *containers* are: wiring errors move from compile time to runtime, and reflection hides the call graph. Interfaces for everything is its own smell.

## Idiomatic Go alternative
Hand-wiring in `main`, with small interfaces declared by the consumer. Reach for a tool only when the graph is large.

## In real systems and the Go standard library
`http.Client.Transport` is an injected dependency. Libraries: Uber's dig/fx wire at runtime by reflection; Google's Wire generated wiring code at compile time ([Go blog](https://go.dev/blog/wire)) but its [repository](https://github.com/google/wire) was archived in August 2025.

## Try to break it
Register two constructors that need each other and read the cycle error. Register two providers for one type: the last silently wins, a typical container hazard.\n\nReading order: `service.go`, `main.go`, `container.go` (the hand-written container).
