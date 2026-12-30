# Request-Reply with Correlation ID

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/request-reply`

**Problem.** Queues are one-way. With a shared reply queue, replies come back in any order.

```
caller A --{id=1}--> [requests] --> inventory
caller B --{id=2}-->                    |
A, B <-- dispatcher (pending: id -> waiter) <-- [replies] {id=2}, {id=1}
```

Files: `rpc.go` (pending map, dispatcher, timeout), `main.go`.

**Use when** you need an answer but the transport is a broker.

**Do not use when** a direct call (HTTP, gRPC) is possible: it is simpler. Criticism: blocking on a queue reply keeps the temporal coupling queues were meant to remove. A timeout does not mean the request was not executed.

**Idiomatic Go.** In process, put a `reply chan` inside the request struct; no ID is needed. IDs are for when the channel cannot cross the wire.

**Real systems.** RabbitMQ's [RPC tutorial](https://rabbitmq.com/tutorials/tutorial-six-javascript.html) uses `correlationId`, and [direct reply-to](https://rabbitmq.com/docs/direct-reply-to) avoids declaring reply queues. In the stdlib, `net/rpc` matches responses to calls by sequence number. EIP: [Request-Reply and Correlation Identifier](https://www.enterpriseintegrationpatterns.com/patterns/messaging/).

**Versus Azure's Asynchronous Request-Reply.** That one is HTTP: return 202 and let the client poll a status URL.

**Try breaking it.** Register the pending entry after sending, and run `go test -count=100`.
