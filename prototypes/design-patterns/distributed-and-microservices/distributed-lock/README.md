# Distributed lock with fencing tokens

**Problem.** A lease can expire while its holder is paused. The holder wakes up and writes, unaware.

    A: lock(token 1) ...pause... ................ write(1) -> rejected
    B:                         lock(token 2) write(2) -> ok

Run: `go run ./design-patterns/distributed-and-microservices/distributed-lock`

**Use when** concurrent writers would corrupt a resource AND the resource can check the token.

**Do not use when** the database can do it (unique constraint, `SELECT ... FOR UPDATE`, compare-and-set on a version). Criticism: without fencing, a distributed lock is only an efficiency hint, not a safety guarantee.

**Idiomatic Go.** `sync.Mutex` inside one process. Across processes, a store-backed lease plus a version check on write.

**Seen in.** Martin Kleppmann, "How to do distributed locking" <https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html>.
