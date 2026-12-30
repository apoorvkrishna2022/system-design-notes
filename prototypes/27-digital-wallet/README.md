# Splitledger: a wallet transfer service (chapter 27)

Transfers between wallets that live on different database shards, done four ways,
with coordinator crashes you can watch. The patterns mirror public descriptions
of TCC in [Apache Seata](https://seata.apache.org/docs/user/mode/tcc/) (including
its [phase-table "fence"](https://seata.apache.org/blog/seata-tcc-fence/)) and of
event sourcing in [LMAX](https://martinfowler.com/articles/lmax.html). Shards,
network and queue are simulated in one process.

```sh
cd prototypes
go run ./27-digital-wallet          # narrated demo
go run ./27-digital-wallet -serve   # API on 127.0.0.1:8027
go test -race ./27-digital-wallet/...
```

```
 distributed transaction                event sourcing + CQRS
 client -> coordinator -> tx log        commands -> ledger (single writer) -> event log
              |  2PC / TCC / Saga                        |          \-> snapshot
        +-----+------+------+                            v
      shard0 shard1 shard2 shard3               read models -> push "applied"
                                         raft group: the same commands on 3 nodes
```

## Layout

```
main.go                  wiring only
internal/
  domain/                Leg, Record, Command, Event, deterministic State (imports only fnv)
  repository/            AccountShard -> Shard | UnfencedShard (wrong on purpose); Cluster
                         TxLog -> MemoryTxLog
                         EventRepository -> FileEventLog
                         SnapshotRepository -> FileSnapshots | NoSnapshots
  service/               coordinator (2pc, tcc, saga), event-sourced ledger, read model
  transport/             HTTP handlers
  raft/ fnv/ crc/        hand-written building blocks
  demo/                  scenarios
```

Dependencies point inward: `transport -> service -> repository -> domain`.

## Chapter concept -> code (under `internal/`)

| Concept | Where |
|---|---|
| Partitioning by hash | `fnv/`, `repository/cluster.go` |
| Why two writes are not a transaction | demo step 2 |
| 2PC, blocking locks | `service/twopc.go`, `repository/shard.go: Prepare/Finish` |
| TC/C, debit-first Try, parallel phases | `service/tcc.go` |
| Phase status table, out-of-order Cancel | `repository/shard.go: branches, Cancel` |
| Saga with compensation (orchestrated) | `service/saga.go` |
| Coordinator crash recovery | `service/coordinator.go: Recover` |
| Command / event / state machine, determinism | `domain/state.go` |
| Append-only log, group commit | `repository/eventlog.go` |
| Snapshots and replay | `repository/snapshot.go`, `service/ledger.go` |
| CQRS and push instead of polling | `service/readmodel.go`, `transport/http.go` |
| Raft replication (simplified) | `raft/raft.go` |

## Built from scratch vs borrowed

Built here: FNV-1a, CRC-32, record framing and torn-write recovery, the three
protocols and their logs, event sourcing, CQRS, a small Raft.
Borrowed: `net/http`, `encoding/json`, `encoding/binary`, `sync`.

Reading order: `domain/transfer.go`, `repository/shard.go`,
`service/coordinator.go`, `twopc.go`, `tcc.go`, `saga.go`, `domain/state.go`,
`repository/eventlog.go`, `service/ledger.go`, `readmodel.go`, `raft/raft.go`.

## Try the API

```sh
B=http://127.0.0.1:8027
curl -s $B/v1/wallet/alice
curl -s -X POST $B/v1/wallet/balance_transfer -d '{"transaction_id":"t1","from_account":"alice","to_account":"bob","amount_cents":500,"protocol":"saga"}'
curl -s $B/v1/wallet/bob
curl -s -X POST $B/v1/es/transfer -d '{"transaction_id":"d1","to_account":"alice","amount_cents":10000}'
curl -s -X POST $B/v1/es/transfer -d '{"transaction_id":"e1","from_account":"alice","to_account":"bob","amount_cents":2500}'
curl -s $B/v1/es/balance/alice
curl -s "$B/v1/es/balance/alice?at=1"
```

## Simplifications, and what production does differently

- Shards are in-memory objects, the coordinator's log is a map that simply
  outlives the "crashed" coordinator. Only the event log and snapshot are on disk.
- Amounts are `amount_cents` integers; the chapter's API uses strings.
- Raft here has no timers, heartbeats, persistence, compaction or membership
  change, and it is shown separately from the sharded transfers. The chapter's
  final design runs one Raft group per shard with Saga or TC/C across them.
- Command queue and event stream are a mutex and channels, not Kafka. The state
  store is a map, not RocksDB; the mmap optimization is shown in chapter 28's
  prototype instead.
- 2PC here fails fast on a locked row; real databases usually wait with a timeout.

## Things to try or break

1. In demo step 6, add more recipients: which protocol's latency grows?
2. In `service/coordinator.go: Recover`, presume *commit* instead of abort for a
   pending TC/C and run the tests.
3. In `raft/raft.go: requestVote`, drop the `upToDate` check and see which test
   shows committed money disappearing.
