# Saga, orchestration style

**Problem.** One business action touches several databases and no single transaction covers them. A half-done order leaves money taken and nothing shipped.

    orchestrator --1--> inventory.reserve     (undo: release)
                 --2--> payment.charge        (undo: refund)
                 --3--> shipping.book  FAIL -> run undo 2, undo 1

Run: `go run ./design-patterns/distributed-and-microservices/saga-orchestration`

**Use when** the flow has many steps, branches or timeouts and you want one place that knows the current state.

**Do not use when** a single database transaction would do. Criticism: no isolation (others can see the reserved stock before rollback), compensations are real business logic and can fail too, and the orchestrator can become a god service.

**Simplified here.** The log is in memory. A crash between `Do` and `Save` would repeat the step, which is why steps must be idempotent. A step that timed out may have succeeded; production code compensates that step as well.

**Idiomatic Go.** A slice of steps plus a persisted state row. Workflow engines such as Temporal take over the persistence and retries.

**Seen in.** <https://microservices.io/patterns/data/saga.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/saga>.
