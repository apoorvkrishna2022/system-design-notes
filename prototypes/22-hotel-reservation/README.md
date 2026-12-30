# 22 - Hotel reservation system

A hotel chain's booking backend: room-type inventory per date, no double booking,
10% overbooking. Modelled on chain/OTA booking systems (the chapter uses a
Marriott-like chain as its example).

## Run

```sh
cd prototypes
go run ./22-hotel-reservation            # narrated demo, a few seconds
go run ./22-hotel-reservation -serve     # API on 127.0.0.1:8022
go test -race ./22-hotel-reservation/...
```

```sh
B=http://127.0.0.1:8022
S=$(date -v+1d +%F); E=$(date -v+3d +%F)      # Linux: date -d '+1 day' +%F
curl -s $B/v1/hotels/245
curl -s "$B/v1/hotels/245/availability?roomType=king&start=$S&end=$E"
curl -s -X POST $B/v1/reservation-ids         # step 1: get an idempotency key
curl -si -X POST $B/v1/reservations -d "{\"reservationID\":\"r1\",\"hotelID\":\"245\",\"roomTypeID\":\"king\",\"startDate\":\"$S\",\"endDate\":\"$E\",\"roomCount\":2,\"guestID\":\"ann\"}"
# run the same POST again: 200 + Idempotent-Replay, nothing new is booked
# add "card":"declined" with a new ID: 402 and the rooms are released
curl -s "$B/v1/reservations?guest=ann"
curl -s $B/v1/reservations/r1
curl -s -X DELETE $B/v1/reservations/r1
```

## Picture

```
client -> HTTP API -> Reservation service ---- one DB, ACID ----> room_type_inventory + reservation
              |               |  saga                               |  row locks, CHECK, WAL
              |               +-------> Payment service (own data)  |
              v                                                     v  change log (CDC)
          LRU/TTL cache <------------------- cache syncer <---------+
```

## Layout and dependency direction

```
main.go                     wiring only: repositories -> services -> handlers
main_test.go                HTTP end to end
internal/
  domain/                   entities, state machine, errors (imports nothing of ours)
  repository/               interfaces + implementations
    repository.go             Store, UnitOfWork, Inventory/Reservation/Hotel/Payment repositories
    txstore.go                on one database
    sharded.go                a second Store: N databases by hash(hotel_id)
    memory.go                 hotels, payments
    cdc.go                    change log -> cache
  service/                  booking saga, 4 concurrency strategies, retry, rates, 2PC, race
  transport/                HTTP, no business rules
  txdb/  lru/  hashfn/      hand-written building blocks
  demo/                     narrated scenarios
```

`transport -> service -> repository (interfaces) -> domain`; the repository
implementations use `txdb`. Services never import `txdb` (their tests do).

## Chapter concept -> code (paths under `internal/`)

| Concept | File / function |
|---|---|
| `room_type_inventory`, one row per date, CRON pre-population | `domain.Inventory`, `service` `Prepopulate` |
| Overbooking percentage | `domain.Inventory.Limit` |
| Race condition (check then update) | `service/strategy.go` `Naive` |
| Pessimistic lock (`SELECT ... FOR UPDATE`) | `Pessimistic`, `txdb/lock.go` |
| Optimistic lock (version + retry) | `Optimistic`, `service/retry.go` |
| Database CHECK constraint | `Constraint`, `repository.RoomCountCheck` |
| Deadlock and lock ordering | `txdb/lock.go` `wouldDeadlock` |
| Idempotency key = unique `reservationID` | `txdb/db.go` `Insert`, `service` `Book` |
| Reservation status state machine | `domain.Status`, `service` `Transition` |
| Saga and compensation, crash recovery | `service` `Book`, `Recover` |
| Two-phase commit (and why it blocks) | `service/twopc.go` |
| Rates that change by date | `service/rates.go` |
| Cache fed by CDC, DB as authority | `repository/cdc.go`, `lru/`, `service/availability.go` |
| Sharding by `hash(hotel_id)` | `repository/sharded.go` |

## Built from scratch vs borrowed

Built here: row lock manager with FIFO queues and deadlock detection,
transactions with a unique key and CHECK constraints, write-ahead log with torn
write recovery, change log and CDC consumer, LRU+TTL cache (own linked list),
FNV-1a hash, retry with exponential backoff and jitter, saga, 2PC.

Borrowed: `net/http` and `encoding/json` (plumbing), `sync`/channels, `os` (files
and fsync), `sort`, `crypto/rand` (unguessable IDs: never invent your own).

Reading order: `domain/domain.go` -> `service/strategy.go` -> `service/race.go`
-> `txdb/lock.go` -> `txdb/db.go` -> `txdb/wal.go` -> `repository/repository.go`
-> `repository/txstore.go` -> `service/reservation.go` -> `repository/cdc.go`.

## Reading the numbers

The race table is measured on your machine, with a 200us pause between each
transaction's read and write. Times and retry counts vary per run. Note that
optimistic locking burns thousands of retries when everyone wants the same rows,
and none when they do not; that is the chapter's trade-off.

## What real production does differently

- MySQL/Postgres provide the locks, constraints and log. InnoDB also detects
  deadlocks and rolls back a victim ([MySQL manual](https://dev.mysql.com/doc/refman/9.7/en/innodb-deadlocks.html)),
  with shared, gap and next-key locks that this toy omits.
- Debezium reads the database's binlog and publishes change events, usually to
  Kafka ([Debezium architecture](https://debezium.io/documentation/reference/stable/architecture.html)).
  Here the "binlog" is an in-memory slice.
- Payment idempotency is persisted and classifies errors as retryable or not; see
  Airbnb's [Avoiding Double Payments](https://medium.com/airbnb-engineering/avoiding-double-payments-in-a-distributed-payments-system-2981f6b070bb).
- Saga state and payment records are durable; here payments live in memory, so
  `-serve` data is gone on exit.
- Also omitted: auth, API gateway and rate limiting, CDN, hotel/room admin CRUD,
  search, room-number assignment at check-in, read replicas.

## Try breaking it

1. In `service/strategy.go` `update`, visit the nights in random order and run the race with
   overlapping stays: deadlock victims appear (and `withRetry` hides them).
2. Make `withRetry` give up after 3 attempts and re-run the demo: watch
   optimistic locking start to fail under contention.
3. Raise the think time in `service/race.go` and compare pessimistic vs constraint time.
