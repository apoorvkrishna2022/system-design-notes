# Cache-aside (lazy loading)

**Problem.** The same rows are read thousands of times and the database is the bottleneck.

```
read:  app -> cache hit? return : read DB, fill cache
write: app -> write DB, delete cache key
```

Run: `go run ./design-patterns/resilience/cache-aside`. Files: `lru.go` (hand-written LRU+TTL), `repo.go`, `main.go`.

**Use it** for read-heavy data that tolerates brief staleness. It is the usual default, and the app still works if the cache is down (mind the load on the DB).

**Pitfalls.** Stale-fill race (demonstrated); stampede on a popular miss (see `request-coalescing`); dual writes are not atomic.

**Versus siblings.** cache-aside: app loads. `read-through`: cache loads. `write-through`: writes update both synchronously. `write-behind`: DB updated later.

**Idiomatic Go.** A small repository decorator that implements the same interface as the database repository.

**Reading.** [AWS whitepaper: caching patterns](https://docs.aws.amazon.com/whitepapers/latest/database-caching-strategies-using-redis/caching-patterns.html)
