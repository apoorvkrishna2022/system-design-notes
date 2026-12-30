# Inbox (idempotent consumer)

**Problem.** Brokers and webhooks deliver at least once. Processing a payment twice credits twice.

    message --> BEGIN
                  ID in inbox? yes -> skip, ack
                  apply effect; insert ID
                COMMIT --> ack

Run: `go run ./design-patterns/distributed-and-microservices/inbox`

**Use when** the effect is not naturally idempotent (`+= 500`).

**Do not use when** the operation already is (`status = 'paid'`, upsert by key). Criticism: the inbox table grows; you must pick a retention window longer than the longest possible redelivery. It cannot cover effects outside the database (sending an e-mail): pass an idempotency key to that API instead.

**Idiomatic Go.** A unique constraint and one `sql.Tx`.

**Seen in.** <https://microservices.io/patterns/communication-style/idempotent-consumer.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/idempotent-consumer>.
