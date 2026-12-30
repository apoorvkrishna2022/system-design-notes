# Publish/Subscribe

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/publish-subscribe`

**Problem.** Checkout calls email, inventory and analytics directly. It is as slow as their sum and fails if any one is down.

```
checkout --publish--> [topic order.placed] --> mailbox --> email
                                           --> mailbox --> inventory
                                           --> mailbox --> analytics (slow, drops)
```

Files: `broker.go` (mailbox per subscriber, non-blocking publish, draining close), `main.go`.

**Use when** several independent parties react to one fact and the publisher does not need their answer.

**Do not use when** you need a reply, a transaction across consumers, or exactly one handler (use a queue). Common criticism: the flow of a business process becomes hard to see, and a plain broker loses events for subscribers that are offline or full.

**Idiomatic Go.** In one process, call a slice of functions, or give each consumer a channel. Closing a channel is Go's built-in broadcast; `context.Context` cancellation uses that idea. A broker is for crossing process boundaries.

**Real systems.** Listed as Publisher-Subscriber in the [Azure pattern catalog](https://learn.microsoft.com/en-us/azure/architecture/patterns/) and as Publish-Subscribe Channel in [Enterprise Integration Patterns](https://www.enterpriseintegrationpatterns.com/patterns/messaging/). Production brokers include Kafka, Google Pub/Sub, Amazon SNS, NATS and Redis Pub/Sub. `os/signal.Notify` in the stdlib delivers one signal to every registered channel, and drops it if the channel is full.

**Try breaking it.** Give analytics a buffer of 100. Make `Publish` send without `select` and watch checkout stall.
