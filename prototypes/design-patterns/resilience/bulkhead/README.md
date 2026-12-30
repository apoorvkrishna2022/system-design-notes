# Bulkhead

**Problem.** All features share one pool of workers or connections. One slow dependency fills it, and unrelated features die with it. Named after the watertight compartments in a ship's hull.

```
without:  [ shared 20 ] <- hung recs take all 20, payments get none
with:     [ recs 5 ]  [ payments 15 ]
```

Run: `go run ./design-patterns/resilience/bulkhead`. Files: `bulkhead.go`, `main.go`.

**Use it** when workloads of different importance share threads, connections or memory.

**Cost.** Idle capacity in one compartment cannot be borrowed by another, and pool sizes need tuning.

**Idiomatic Go.** A buffered channel semaphore as here (or `golang.org/x/sync/semaphore`); separate `http.Client`s with `Transport.MaxConnsPerHost`; separate `sql.DB` pools with `SetMaxOpenConns`.

**Versus others.** Bulkhead limits *concurrency per compartment*; rate limiting limits *requests per unit time*; circuit breaker reacts to *failures*.

**Reading.** [Azure: Bulkhead pattern](https://learn.microsoft.com/azure/architecture/patterns/bulkhead)
