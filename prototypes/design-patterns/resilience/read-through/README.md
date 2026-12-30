# Read-through cache (with negative caching)

**Problem.** Every caller repeats the "check cache, load, fill" code, and lookups of missing keys always reach the database.

```
app -> cache --miss--> loader -> DB
       (the app never talks to the DB)
```

Run: `go run ./design-patterns/resilience/read-through`. Files: `cache.go`, `main.go`.

**Use it** when many callers need the same loading rule.

**When not.** When loading differs per caller or needs request context. Negative entries delay visibility of newly created keys (invalidate on create). This minimal version has no size bound and no stampede protection (see `cache-aside` for LRU, `request-coalescing`).

**Versus cache-aside.** Same traffic pattern; the difference is who owns the loading.

**Idiomatic Go.** A struct with a loader function, as here; `golang/groupcache` is a well-known read-through cache.

**Reading.** [AWS whitepaper: caching patterns](https://docs.aws.amazon.com/whitepapers/latest/database-caching-strategies-using-redis/caching-patterns.html)
