# conveyor: a small Kafka-like log broker (chapter 19)

Inspired by Apache Kafka: partitioned append-only logs, pull consumers, consumer
groups, leader/follower replication with an in-sync replica set (ISR).
Everything runs in one process; brokers are structs with their own directories.

```
go run ./19-message-queue            # narrated demo
go run ./19-message-queue -serve     # HTTP :8019, binary protocol :9019
go test -race ./19-message-queue/...
```

## Picture

```
 Producer --(partition = hash(key) % N, batch, acks, seq no)--> leader broker
                                                                  | segment files
                               followers PULL  <------------------+
                               ISR, high watermark (committed)
 Consumer group --join/heartbeat--> Coordinator --> assignment (generation)
        \--fetch(offset) up to high watermark          offsets -> __offsets topic
```

## Layout

```
main.go              wiring only: log factory -> cluster -> offsets -> coordinator -> handlers
internal/
  domain/            Record, Msg, Acks, PartitionInfo, errors (imports no other layer)
  repository/        PartitionLog (FileLog | MemoryLog), OffsetRepository (TopicOffsets),
                     LedgerRepository (FileLedger)
  service/           replication, producer, coordinator, consumer semantics
  transport/         HTTP API and binary TCP protocol, no broker logic
  checksum/ partitioner/ codec/ timewheel/   hand-written building blocks
  demo/              the narrated scenarios
```

Dependencies point inwards: `transport -> service -> repository -> codec -> domain`.
Services receive repositories through constructors, so the tests run the whole
broker on `MemoryLog`, while the demo and server use `FileLog`.

## Chapter concept -> code (paths under `internal/`)

| Concept | File / function |
|---|---|
| Append-only WAL, segments, sparse index | `repository/filelog.go`, `repository/segment.go` |
| Message structure with CRC, same bytes on disk and wire | `codec/record.go` |
| Torn-write recovery | `openSegment` |
| Key to partition | `partitioner/partitioner.go` |
| Routing and retry inside the producer | `service/producer.go` |
| ACK 0 / 1 / all | `Cluster.Produce`, `awaitHW` |
| Follower pull, ISR, high watermark | `fetchFollowers`, `shrinkISR`, `advanceHW` |
| Broker failure, leader election, unclean election | `Kill`, `elect` |
| Log divergence after failover | `replica.reconcile` |
| Idempotent producer | `appendLocked`, `replica.track` |
| Consumer groups, heartbeats, rebalance, fencing | `service/coordinator.go` |
| State storage (committed offsets) | `repository/offsets.go` |
| At-most / at-least / exactly-once | `service/consumer.go` |
| Batching, throughput vs latency | `demo/batching.go` |
| Retention | `FileLog.ApplyRetention` |
| Tag filtering | `Cluster.Fetch` |
| Delayed messages (hierarchical timing wheel) | `timewheel/timewheel.go` |
| Wire protocol | `transport/tcp.go` |

## Built from scratch vs borrowed

**From scratch:** CRC32, FNV-1a partitioner, record encoding, segmented log and
sparse index, recovery, replication/ISR/election, idempotence, group
coordinator, assignors, timing wheel, framed TCP protocol.

**Borrowed:** `os` files, `encoding/binary` (byte order only), `sort`/`slices`
binary search, `net`/`net/http`, `sync`, `encoding/json` for the HTTP API and
the demo ledger. None of these is the lesson.

**Suggested reading order:** `domain` -> `codec` -> `repository/segment.go` ->
`repository/filelog.go` -> `service/replica.go` -> `service/cluster.go` ->
`service/producer.go` -> `service/coordinator.go` -> `service/consumer.go` ->
`timewheel` -> `transport/tcp.go`.

## curl (with `-serve`)

```bash
B=http://127.0.0.1:8019
curl -X POST "$B/topics/orders/messages?key=asha&acks=all" -d 'order-1'   # reply names the partition
curl "$B/topics/orders/partitions/2/messages?offset=0"
curl "$B/topics/orders"                                 # leaders, ISR, high watermarks
curl -X POST $B/brokers/2/kill                          # leader failover
curl "$B/topics/orders/partitions/2/messages?offset=0"  # data still there
curl -X POST $B/brokers/2/restart
curl -X POST "$B/groups/billing/members/c1?topic=orders"   # join; note "generation"
curl -X POST "$B/groups/billing/members/c2?topic=orders"   # c2 joins: ready=false
curl -X POST "$B/groups/billing/members/c1?topic=orders"   # c1 rejoins: plan is ready
curl -X POST "$B/groups/billing/members/c1/commit?generation=2&partition=0&offset=1"
curl -X POST "$B/groups/billing/members/c1/commit?generation=1&partition=0&offset=9"  # 409, stale
```
Members that do not re-join within 30s are expired. The binary protocol on
:9019 is used through `Client` in `internal/transport/tcp.go`.

## What real Kafka does differently

- Brokers are separate machines; cluster metadata is managed by a KRaft
  controller quorum (consensus), which here is a single in-memory struct.
- ISR membership is time based (`replica.lag.time.max.ms`). We use the message
  count lag from the chapter; try a large batch to see why that is brittle.
- Durability comes mainly from replication; data is written to the OS page cache
  and not fsynced per write. the last argument of `OpenFileLog` shows the alternative.
- Divergence is resolved with leader epochs exchanged over the protocol; we walk
  the logs backwards comparing the epoch stored in each record.
- Transactions (atomic writes to several partitions plus offsets) are not built.
  "Exactly-once" here is the idempotent producer plus a sink that stores the
  offset atomically with its result.
- Index files on disk, zero-copy transfer, compression, long polling.
- Simplified here: eager stop-the-world rebalance run by the coordinator on the
  group leader's behalf; delayed messages live in memory and are lost on restart.

Reference: [Kafka design documentation](https://kafka.apache.org/42/design/design/)

## Try / break

1. In `internal/demo/demo.go` (`Run`), set `MinISR: 1` and watch `acks=all` succeed with one copy.
2. Set `UncleanElect: true`, stall followers, grow the ISR down to the leader,
   kill it: the partition stays available and loses committed data.
3. Change `indexEvery` or the segment size passed to `OpenFileLog` and re-run the tests and demo.
