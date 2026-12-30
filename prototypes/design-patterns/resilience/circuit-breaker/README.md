# Circuit breaker

**Problem.** A dependency is down. Every request still calls it, waits for the timeout, and ties up resources while also hammering the thing that is trying to recover.

```
CLOSED --too many failures--> OPEN --cool-down--> HALF-OPEN --probes ok--> CLOSED
                                ^----------------probe fails----|
```

Run: `go run ./design-patterns/resilience/circuit-breaker`. Files: `breaker.go`, `main.go`.

**Use it** around remote calls that can fail for seconds or minutes.

**When not / criticism.** In-process calls; very low traffic (too few samples). One breaker for many shards can cut off healthy ones. Open/half-open behaviour is hard to test and tune.

**Idiomatic Go.** Libraries such as `sony/gobreaker`; wrap it in an `http.RoundTripper` to make it transparent. The stdlib has no breaker.

**Real systems.** Netflix Hystrix popularised it (now in maintenance mode); service meshes offer related outlier detection.

**Reading.** [Azure: Circuit Breaker pattern](https://learn.microsoft.com/azure/architecture/patterns/circuit-breaker)
