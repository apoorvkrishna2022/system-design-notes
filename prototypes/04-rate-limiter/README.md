# Tollgate: an API gateway rate limiter (chapter 4)

Inspired by two published designs: Stripe's limiters (token bucket in a central
Redis, plus concurrency limiting and load shedding, failing open) and
Cloudflare's rate limiting (the two-counter sliding window approximation and
caching of "this client is blocked"). A teaching model, not a copy of either.

## Run

```sh
cd prototypes
go run ./04-rate-limiter              # narrated demo, about 7s
go run ./04-rate-limiter -serve       # http://127.0.0.1:8004  (-rules file.json, -addr)
go test -race ./04-rate-limiter/...
```

```sh
U=http://127.0.0.1:8004
curl -i -H "X-API-Key: alice" $U/v1/charges              # X-RateLimit-* headers
for i in $(seq 1 12); do curl -s -o /dev/null -w "%{http_code} " -H "X-API-Key: alice" $U/v1/charges; done; echo
for i in $(seq 1 7); do curl -s -o /dev/null -w "%{http_code} " $U/login; done; echo   # 5 per minute per IP
for i in $(seq 1 8); do curl -s -o /dev/null -w "%{http_code} " -H "X-API-Key: carol" "$U/v1/report?work=1s" & done; wait; echo
curl -XPUT $U/admin/rules -d '{"rules":[{"name":"strict","path_prefix":"/","key":"ip","algorithm":"fixed_window","limit":2,"window":"1m"}]}'
curl $U/admin/metrics
```

## Request path

```
client -> gateway A --+                      +--> 429 + Retry-After
          gateway B --+-- TAKE (RESP/TCP) --> counter store (one atomic step per command)
             |        +                      +--> allowed -> backend
             +-- rules (swapped atomically), local "blocked until" cache,
                 concurrency cap, load shedder
```

## Layout (repository pattern)

```
04-rate-limiter/
  main.go               wiring only: repositories -> service -> handler
  internal/
    domain/             Decision, Spec, Rule, Config, errors
    repository/         LimiterRepository: Memory (per process) / Remote (shared)
                        CounterRepository: Naive / Locked / Incr / Script
                        RuleRepository: Rules (validated, hot-reloadable)
    service/            which rules apply, fail open/closed, shadow, shedding
    transport/          HTTP: identity, status codes, headers, admin
    ratelimit/          the five algorithms, one per file
    skiplist/ resp/ kvstore/ gcounter/     building blocks
    demo/               the narrated scenarios
```

Dependencies point inwards: `transport -> service -> repository interfaces -> domain`.
`ratelimit` is pure computation used by both repositories (inside this process,
or inside the store the way a Lua script runs inside Redis).

## Concept -> code (under `internal/`)

| Chapter concept | File / function |
|---|---|
| Token bucket, leaky bucket | `ratelimit/tokenbucket.go`, `ratelimit/leakybucket.go` |
| Fixed window and its edge burst | `ratelimit/fixedwindow.go`, demo scenario 1 |
| Sliding window log (sorted set) | `ratelimit/slidinglog.go`, `skiplist/` |
| Sliding window counter | `ratelimit/slidingcounter.go` |
| Middleware / API gateway placement | `transport/http.go` `Gateway` |
| Redis-like counter store | `kvstore/server.go`, `resp/resp.go` |
| Race condition; lock, INCR, script | `repository/counters.go` |
| Throttle rules | `repository/rules.go` `DefaultRules` |
| 429 and rate limit headers | `transport/http.go` `ServeHTTP` |
| Fault tolerance (fail open / closed) | `service/limiter.go` `Check` |
| Multi data center, eventual consistency | `gcounter/` |
| Monitoring, safe rollout | `service.Stats`, `GET /admin/metrics`, rule `shadow` |

## Choosing an algorithm

Run the demo and compare. Token bucket: small state, allows bursts up to the
bucket size (so one window can see almost 2x the rate). Leaky bucket: smooth
output, adds delay. Fixed window: cheapest, 2x burst at edges. Sliding log:
exact, memory grows with the limit. Sliding counter: three numbers, close to
exact but not a hard guarantee.

The demo's sliding counter can put up to about 13% more than the limit into one
window under overload with random arrivals. Cloudflare's post reports much
smaller error on its own traffic; accuracy depends on how evenly requests
arrive, so measure on yours.

## Built from scratch vs borrowed

Hand-written: the five algorithms, skip list, ring-buffer queue, RESP protocol
over raw TCP, the store and its connection pool, distributed lock with
exponential backoff, rule reload, concurrency limiter, load shedder, G-counter.

From the standard library: `net` (TCP), `net/http` (gateway plumbing),
`encoding/json` (rule file), `sync`, `time`, `math/rand` (skip list levels and
test traffic).

**Reading order** (under `internal/`): `domain/`, `ratelimit/` (in the order of the
table), `skiplist/`, `repository/counters.go`, `resp/`, `kvstore/`,
`repository/`, `service/`, `transport/`, `gcounter/`, `demo/`.

## What real production does differently

- Redis (often a cluster, keys spread by hash) replaces the toy store, with Lua scripts for atomicity; replicas and failover keep it available.
- API keys are authenticated before being used as rate limit keys, and the client IP comes from a trusted proxy.
- The admin endpoints are authenticated and on a separate network.
- `Memory` here never evicts idle keys.
- A request rejected by a later rule has already used quota from earlier rules.
- The store's state is lost on restart, which briefly resets every limit.
- The local block cache is per gateway and keeps expired entries until that key is seen again.

## Try / break

1. Change the `charges` rule to `fixed_window` through `PUT /admin/rules` and time two bursts around a second boundary.
2. In `internal/demo/demo.go` `race`, set the store delay to 0 and see how often the naive version still over-admits.
3. In `internal/transport/http.go`, swap the order of `Admit` and `Check` and think about which requests now consume quota.

## References

- Stripe, Scaling your API with rate limiters: https://stripe.com/blog/rate-limiters
- Cloudflare, How we built rate limiting capable of scaling to millions of domains: https://blog.cloudflare.com/counting-things-a-lot-of-different-things/
