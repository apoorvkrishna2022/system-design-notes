# Deadline propagation

**Problem.** The user's request times out at the edge, but services further down keep computing an answer nobody will read. Under overload this wasted work feeds the overload.

```
gateway [100ms] --header: 100--> orders [spends 20ms, 80 left] --> db needs 200ms: reject now
```

Run: `go run ./design-patterns/resilience/deadline-propagation`. Files: `deadline.go` (encode/decode/admit), `main.go`.

**Use it** in any call chain two or more hops deep.

**When not.** Work that must finish even if the caller leaves (committing a payment, writing an audit record): detach with `context.WithoutCancel` and give it its own limit.

**Timeout vs deadline.** A timeout is "how long this step may take"; a deadline is "when the whole request stops mattering". Propagate the deadline, send it as a remaining duration.

**Idiomatic Go / real systems.** `context.Context` does this in-process. It does not cross the network by itself; gRPC carries it in a `grpc-timeout` header, plain HTTP needs your own header as here.

**Reading.** [Google SRE book: Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)
