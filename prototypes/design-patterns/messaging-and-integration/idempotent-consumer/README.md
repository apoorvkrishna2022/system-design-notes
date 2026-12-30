# Idempotent Consumer

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/idempotent-consumer`

**Problem.** Reliable queues redeliver. A consumer that adds money on every delivery pays twice.

```
message{id} --> BEGIN; insert id (unique); update balance; COMMIT --> ack
                  '-- id already there: skip, still ack
```

Files: `wallet.go` (naive, half-fixed and atomic versions), `main.go`.

**Use when** delivery is at-least-once, which covers most queues and webhooks.

**Do not need it when** the operation is already idempotent ("set status = paid"). Criticism: the ID table grows and needs a retention window longer than the longest redelivery. It cannot make an external side effect (sending an email) atomic with your database; pass an idempotency key to that service instead.

**Idiomatic Go.** A map guarded by a mutex, as here; `sync.Once` for once-per-process work.

**Real systems.** [Idempotent Consumer](https://learn.microsoft.com/en-us/azure/architecture/patterns/) in the Azure catalog, [Idempotent Receiver](https://www.enterpriseintegrationpatterns.com/patterns/messaging/) in EIP.

**Try breaking it.** In `Apply`, unlock between the check and the write, then run `go test -race -count=100`.
