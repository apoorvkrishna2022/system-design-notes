# Transactional outbox

**Problem.** "Save to DB, then publish to broker" is a dual write. Either side can fail alone.

    service --one tx--> [orders table | outbox table]
                                          |
                           relay polls ---+--> broker  (then mark sent)

Run: `go run ./design-patterns/distributed-and-microservices/transactional-outbox`

**Use when** a state change must reliably produce a message.

**Do not use when** losing a notification is acceptable. Criticism: extra table and relay, polling load and latency, duplicates are guaranteed to happen eventually.

**Idiomatic Go.** `database/sql` transaction inserting into both tables; a ticker goroutine as relay (`SELECT ... FOR UPDATE SKIP LOCKED` for several relays). The alternative to polling is log tailing (see `../transaction-log-tailing`).

**Seen in.** <https://microservices.io/patterns/data/transactional-outbox.html>.
