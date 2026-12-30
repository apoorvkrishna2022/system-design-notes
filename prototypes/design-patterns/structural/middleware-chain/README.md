# Middleware chain

Run from `prototypes/`: `go run ./design-patterns/structural/middleware-chain`

**Problem.** Logging, panic recovery, authentication and rate limiting apply to every endpoint. Copied into handlers, one endpoint eventually ships without them.

```
request -> Logging -> Recover -> Auth -> RateLimit -> mux -> handler
response <----------------------------------------------------'
          a layer may answer itself and stop the chain (401, 429)
```

Read: `middleware.go`, then `main.go`.

**Use when** cross-cutting concerns apply uniformly to many handlers.

**Do not use when** the logic belongs to one endpoint or is business logic. Common criticism: implicit control flow, order dependencies (rate limit needs the user `Auth` put in the context), untyped context values.

**Idiomatic Go.** `func(http.Handler) http.Handler`. This needs no framework.

**Seen in.** `http.TimeoutHandler`, `http.MaxBytesHandler` and `http.StripPrefix` are stdlib middleware; gRPC interceptors are the RPC form. See also this [post by Mat Ryer](https://medium.com/@matryer/4375c1246e81).

**Versus neighbours.** Structurally it is stacked decorators; behaviourally it is Chain of Responsibility, because any link may stop the request. It is not one of the GoF structural seven.

**Simplified:** rate-limit buckets are never evicted, the limit is per process, and failed logins are not limited because `Auth` runs first.
