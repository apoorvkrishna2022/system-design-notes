# Write-behind (write-back) cache

**Problem.** Very frequent small writes (views, likes, presence) overwhelm the database.

```
Incr -> memory (ack now) ...later... batch -> DB
```

Run: `go run ./design-patterns/resilience/write-behind`. Files: `counter.go`, `main.go`.

**Use it** when writes are hot and losing the last few seconds is acceptable.

**When not / criticism.** Money, orders, anything acknowledged as durable. Readers of the database see old values. A batch that half-succeeds or times out can be applied twice when retried.

**Make it safer.** Append to a write-ahead log or queue before acknowledging; bound the dirty set (backpressure); flush on shutdown.

**Idiomatic Go.** A map under a mutex plus a `time.Ticker` goroutine; swap the map and write outside the lock.

**Reading.** [AWS whitepaper: caching patterns](https://docs.aws.amazon.com/whitepapers/latest/database-caching-strategies-using-redis/caching-patterns.html)
