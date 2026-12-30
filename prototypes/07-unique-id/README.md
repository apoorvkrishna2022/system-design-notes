# Mintline: a unique-ID service (chapter 07)

Inspired by Snowflake, the generator Twitter announced in 2010
([post](https://blog.x.com/engineering/en_us/a/2010/announcing-snowflake)), with
the chapter's alternatives next to it: database ticket servers as described by
[Flickr](https://code.flickr.net/2010/02/08/ticket-servers-distributed-unique-primary-keys-on-the-cheap/),
multi-master auto-increment, and UUIDs ([RFC 9562](https://rfc-editor.org/rfc/rfc9562.html)).

```
go run ./07-unique-id              # narrated demo (from prototypes/)
go run ./07-unique-id -serve       # http://127.0.0.1:8007  (-dc N -machine N)
go test -race ./07-unique-id/...
```

```
| 0 | 41 bits: ms since 2024-01-01 | 5: datacenter | 5: machine | 12: sequence |

registry (ZooKeeper/etcd) --leases (dc,machine)--> generator --mint locally--> caller
                                                      |
                                                      +--> high-water mark on disk
```

## Try the server
```
curl 'http://127.0.0.1:8007/id?n=3'
curl http://127.0.0.1:8007/decode/<id from above>
curl http://127.0.0.1:8007/uuid
curl http://127.0.0.1:8007/ticket
curl -X POST 'http://127.0.0.1:8007/clock?skew=-500'     # next /id waits about 0.5s
curl http://127.0.0.1:8007/id
curl -X POST 'http://127.0.0.1:8007/clock?skew=-60000'   # next /id returns 503
curl -i http://127.0.0.1:8007/id
```

## Layout
```
main.go                    wiring: repositories -> services -> handler, demo or -serve
internal/domain/           ID bit layout, Decode, errors, Lease
internal/clock|uuid|base62|btree/   hand-written building blocks
internal/repository/       HighWaterRepository (memory, file), LeaseRepository (memory)
internal/service/          Snowflake generator, registry, ticket server, counters
internal/transport/        HTTP handlers
internal/demo/             narrated scenarios

main -> transport / demo -> service -> repository (interfaces) -> domain
```
The memory and file versions of `HighWaterRepository` are interchangeable; demo 2
shows the memory one reissuing a ticket after a restart.

## Chapter concept -> code (under `internal/`)
| Concept | Where |
|---|---|
| Multi-master replication | `service/counters.go`; demo 1 |
| Ticket server, SPOF | `service/ticket.go`; demo 2 |
| UUID | `uuid/uuid.go`; demo 3 |
| Snowflake bit layout | `domain/domain.go` |
| Sequence number (4096/ms) | `service/snowflake.go`: `Next`; demo 4 |
| Datacenter/machine IDs | `service/registry.go`; demo 5 |
| Clock synchronisation | `clock/`, `service/snowflake.go`: `RollbackPolicy`; demo 6 |
| Sortable by time | `btree/btree.go`; demo 7 |

## Built from scratch vs borrowed
**Hand-written:** the Snowflake bit packing and clock handling, lease registry,
ticket server and block allocation, UUIDv4/v7 layout, base62, the B+tree with its
LRU buffer pool.
**Borrowed:** `crypto/rand` (never invent randomness for IDs), `encoding/binary`,
`bytes.Compare`, `slices.Sort`, `net/http`, `encoding/json`, `os`, `sync`.

**Reading order:** `domain/domain.go`, `service/snowflake.go`, `clock/clock.go`,
`repository/`, `service/registry.go`, `service/ticket.go`, `service/counters.go`,
`uuid/uuid.go`, `btree/btree.go`, `demo/demo.go`.

## What real production does differently
- The registry is a replicated consensus service; here it is one map. A generator
  must stop minting as soon as it cannot renew its lease (the server here takes
  `-dc/-machine` flags instead of leasing).
- Clocks are disciplined by NTP, and rollbacks are alerted on.
- IDs are only roughly ordered across machines: clock differences between hosts
  can reorder IDs made close together.
- IDs reveal creation time and, roughly, volume. Do not use them as secrets.
- The ticket server here is a file; a real one is a database reached over the network.
- The B+tree keeps everything in memory and only counts what would be page reads.

## Try to break it
1. Remove the lock in `Generator.Next` and run `go test -race ./07-unique-id/...`.
2. Start two servers with the same `-machine` on different `-addr` and compare IDs
   (nothing detects the clash: that is the job of the lease registry).
3. Change `SeqBits` to 4 and watch how often the sequence runs out.
