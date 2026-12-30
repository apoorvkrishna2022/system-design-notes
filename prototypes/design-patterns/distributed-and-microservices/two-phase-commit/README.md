# Two-phase commit (2PC)

**Problem.** A transaction spans two databases and must be all-or-nothing.

    coordinator --prepare--> A, B      (vote yes = lock and promise)
    coordinator writes decision
    coordinator --commit/abort--> A, B

Run: `go run ./design-patterns/distributed-and-microservices/two-phase-commit`

**Use when** you need real atomicity across a few resources you control, with short transactions (often inside one distributed database).

**Do not use when** participants are independent services or third-party APIs: use a saga. Criticism: it is blocking. If the coordinator dies, prepared participants cannot decide alone and keep their locks.

**Simplified here.** The coordinator log and votes are in memory and calls cannot time out; only the decision points are modelled.

**Idiomatic Go.** There is no stdlib XA support; you rarely write this yourself.

**Seen in.** XA transactions and PostgreSQL's `PREPARE TRANSACTION` expose the participant side. Distributed databases run 2PC over replicated (consensus-backed) participants to reduce the blocking.
