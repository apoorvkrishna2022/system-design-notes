# CQRS (Command Query Responsibility Segregation)

**Problem.** The model that protects invariants on write is a poor shape for heavy reads, and the two loads scale differently.

    commands --> write model --changes--> read model <-- queries
                 (rules)       (async)    (pre-shaped)

Run: `go run ./design-patterns/distributed-and-microservices/cqrs`

**Use when** reads and writes differ sharply in shape or volume.

**Do not use when** it is plain CRUD; this is the most common over-engineering mistake here. Criticism: two models to maintain and stale reads (a user may not see their own write).

**CQRS vs event sourcing vs materialized view.** CQRS splits read and write models. Event sourcing stores history as the truth. A materialized view is one precomputed query result. CQRS does not require event sourcing.

**Idiomatic Go.** Two small interfaces (`Commander`, `Querier`) over the same database are often enough.

**Seen in.** <https://microservices.io/patterns/data/cqrs.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs>.
