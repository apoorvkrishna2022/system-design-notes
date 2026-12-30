# Load shedding

**Problem.** Offered load exceeds capacity. If you accept everything, the queue grows, every answer arrives after the client gave up, and useful throughput (goodput) goes to nearly zero.

```
requests -> [ admit? by priority + in-flight count ] --yes--> short queue -> workers
                      |no
                      v  503 immediately (cheap)
```

Run: `go run ./design-patterns/resilience/load-shedding`. Files: `shedder.go`, `main.go` (deterministic simulation).

**Use it** on any service that can receive more than it can serve.

**When not / criticism.** Rejecting still costs something; the limit must come from load testing (or be adaptive, e.g. based on queueing delay). Shed requests that get retried immediately make it worse, so pair with backoff. Do not shed health checks.

**Idiomatic Go.** An HTTP middleware around this `Admit`; `golang.org/x/net/netutil.LimitListener` caps connections.

**Versus others.** Load shedding protects the server from *total* overload; rate limiting enforces *per-client* quotas; backpressure slows the producer instead of rejecting.

**Reading.** [AWS: Using load shedding to avoid overload](https://aws.amazon.com/builders-library/using-load-shedding-to-avoid-overload)
