# Event sourcing

**Problem.** Overwriting state destroys history: no audit, no replay, no way to answer "what was it last Tuesday?".

    command -> load events -> fold into state -> decide -> append event (if version unchanged)

Run: `go run ./design-patterns/distributed-and-microservices/event-sourcing`

**Use when** history is part of the domain (ledgers, order lifecycles, audit).

**Do not use when** you only need current state. Criticism: event schemas live forever (versioning is hard), queries need separate read models, and deleting personal data from an append-only log is awkward.

**Idiomatic Go.** A pure `Apply(state, event) state` function plus a table with a unique `(stream_id, version)` constraint.

**Seen in.** <https://microservices.io/patterns/data/event-sourcing.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing>.
