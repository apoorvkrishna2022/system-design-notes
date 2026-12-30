# Decorator

Run from `prototypes/`: `go run ./design-patterns/structural/decorator`

**Problem.** A pricing client needs retry, caching and metrics. Putting them inside the client, or at each call site, tangles them with the business call and you cannot test or reorder them.

```
caller -> Measure -> Cache -> Retry -> Measure -> Flaky (real service)
          every box implements PriceSource
```

Read: `price.go`, then `main.go`.

**Use when** you want to add behaviour around an interface without changing the implementation, and combine those behaviours freely.

**Do not use when** there is one fixed behaviour (write it inline). Common criticism: order is significant but invisible to the type system; long stacks make stack traces noisy; a wrapper can hide optional interfaces of the thing it wraps (an `http.ResponseWriter` wrapper may lose `http.Flusher`).

**Idiomatic Go.** `func(Iface) Iface`, plus a func type adapter, as here.

**Seen in.** `bufio.NewReader`, `gzip.NewWriter` and `io.LimitReader` wrap a reader or writer and return one; HTTP middleware is the same shape ([overview](https://ehabterra.github.io/design-patterns/decorator/)).

**Deliberately missing:** backoff jitter, single-flight on cache misses, cache size bound.
