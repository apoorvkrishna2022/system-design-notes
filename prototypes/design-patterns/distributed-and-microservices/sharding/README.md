# Sharding

**Problem.** One database cannot hold the data or take the write load.

    app --> router(shard key) --> shard 0 | shard 1 | shard 2 | ...

Run: `go run ./design-patterns/distributed-and-microservices/sharding`

**Use when** vertical scaling, indexing, caching and read replicas are exhausted.

**Do not use when** they are not. Criticism: cross-shard joins and transactions get hard, a bad shard key makes hot spots, resharding is an operation in itself.

**Strategies.** Hash (even, no range scans), range (scans, hot spots), directory/virtual buckets (flexible, needs a lookup table). Consistent hashing is another way to move few keys (see `prototypes/05-consistent-hashing`).

**Idiomatic Go.** A repository that wraps `[]*sql.DB` and picks one by key, as here.

**Seen in.** Vitess shards MySQL; several databases shard natively. <https://learn.microsoft.com/en-us/azure/architecture/patterns/sharding>.
