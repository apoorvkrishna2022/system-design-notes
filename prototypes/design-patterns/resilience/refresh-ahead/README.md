# Refresh-ahead / stale-while-revalidate

**Problem.** Whoever asks just after a popular entry expires pays the full load latency.

```
age < fresh          : serve
fresh < age < stale  : serve old value NOW, reload in background (once)
older                : wait for reload
```

Run: `go run ./design-patterns/resilience/refresh-ahead`. Files: `cache.go`, `main.go`.

**Use it** for hot, slow-to-compute data where slightly old is fine: rates, feeds, config.

**When not.** Balances, stock levels, permissions. Refreshing cold keys wastes work. Cold misses are not coalesced here (see `request-coalescing`), and the loader needs its own timeout.

**Terms.** Refresh-ahead proactively reloads before expiry; stale-while-revalidate serves after expiry while reloading. This is the second, which achieves the same goal. HTTP has a `stale-while-revalidate` Cache-Control extension (RFC 5861).

**Reading.** [Overview of caching strategies](https://dev.to/ratneshmaurya/five-caching-strategies-every-backend-dev-should-know-3oi8)
