# Saga, choreography style

**Problem.** Same as orchestration, without a central coordinator.

    OrderPlaced -> [inventory] StockReserved -> [payments] PaymentCaptured -> [orders] confirmed
                                                          PaymentFailed   -> [inventory] releases stock

Run: `go run ./design-patterns/distributed-and-microservices/saga-choreography`

**Use when** the flow is short (2 to 4 participants) and teams should stay independent.

**Do not use when** the flow is long or branches. Criticism: nobody can read the whole workflow in one file, event cycles are easy to create, and "where is order 7 stuck?" needs tracing.

**Orchestration vs choreography.** Orchestration sends commands ("charge this"); choreography publishes facts ("stock reserved") and lets others decide.

**Simplified here.** The bus is in-process and reliable. Production needs a transactional outbox to publish and an inbox to deduplicate (see those folders).

**Idiomatic Go.** Within one process, channels or a small subscriber map; across services, a broker.

**Seen in.** <https://microservices.io/patterns/data/saga.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/choreography>.
