# Write-through cache

**Problem.** After a write, readers see the old cached value.

```
write: app -> cache layer -> DB (first) -> cache, then acknowledge
read:  app -> cache
```

Run: `go run ./design-patterns/resilience/write-through`. Files: `store.go`, `main.go`.

**Use it** when data is read soon after writing and staleness is not acceptable.

**When not.** Write-heavy data that is rarely read (slower writes, polluted cache). It is only consistent if **every** writer goes through this layer; with several app instances you need a shared cache and ordering per key.

**Versus `write-behind`.** Write-through acknowledges after the DB; write-behind acknowledges before it.

**Reading.** [AWS whitepaper: caching patterns](https://docs.aws.amazon.com/whitepapers/latest/database-caching-strategies-using-redis/caching-patterns.html)
