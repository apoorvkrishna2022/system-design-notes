# Transaction log tailing (change data capture)

**Problem.** Caches, search indexes and other services drift when the application must remember to update each of them.

    app --> database --appends--> write-ahead log --tail from offset--> search index

Run: `go run ./design-patterns/distributed-and-microservices/transaction-log-tailing`

**Use when** several downstream copies must follow one database, or as the relay for a transactional outbox.

**Do not use when** a single consumer can be fed with an outbox poller. Criticism: couples consumers to the database schema and log format, and needs database-specific tooling.

**Simplified here.** A JSON-lines file stands in for the binary WAL, without fsync.

**Idiomatic Go.** Consume a CDC tool's stream; only database tooling parses WALs directly.

**Seen in.** <https://microservices.io/patterns/data/transaction-log-tailing.html>. Debezium is a widely used open-source CDC tool.
