# QuorumKV: a leaderless replicated key-value store (chapter 06)

Inspired by Amazon's Dynamo design: consistent hashing, vector clocks, quorums,
sloppy quorum with hinted handoff, Merkle trees and gossip
([overview](https://en.wikipedia.org/wiki/Dynamo_(storage_system)),
[paper summary](https://mwhittaker.github.io/papers/html/decandia2007dynamo.html)),
with a Cassandra-like write path
([storage engine docs](https://cassandra.apache.org/doc/latest/cassandra/architecture/storage-engine.html)).

```
go run ./06-kv-store                      # narrated demo (from prototypes/)
go run ./06-kv-store -serve               # 6 nodes on http://127.0.0.1:8006
go run ./06-kv-store -serve -sloppy=false -w 3 -r 1
go test -race ./06-kv-store/...
```
A freshly built binary can take a few seconds to start listening on macOS.

```
client -> coordinator --hash ring--> N home replicas (different zones)
              |  wait for W or R        |  down? next node takes a hint (sloppy)
              v                         v
        vector clocks            commit log -> memtable -> SSTables + Bloom filter
background: gossip heartbeats, hinted handoff, Merkle anti-entropy
```

## Try the server
```
B=http://127.0.0.1:8006
curl -X PUT $B/kv/cart -d milk
curl $B/kv/cart                                  # note the "token": T
curl -X PUT "$B/kv/cart?context=T" -d milk,eggs
curl -X PUT "$B/kv/cart?context=T&node=n4" -d milk,beer   # same token: conflict
curl $B/kv/cart                                  # two siblings, new token U
curl -X PUT "$B/kv/cart?context=U" -d beer,eggs,milk      # resolved
curl -X POST "$B/admin/kill?node=n3"             # wait 3s, then:
curl $B/cluster                                  # others suspect n3
curl -X PUT $B/kv/k2 -d v                        # "hinted" if n3 is a replica
curl -X POST "$B/admin/revive?node=n3"
curl -X POST "$B/admin/partition?nodes=n1,n2"
curl -X POST $B/admin/heal
curl -X POST "$B/admin/wipe?node=n2"             # disk replaced
curl -X POST $B/admin/sync                       # Merkle anti-entropy
curl -X DELETE "$B/kv/cart?context=V"            # V = token from the latest GET
```
A DELETE (or PUT) without `context` is a blind write: it becomes one more
sibling instead of replacing what is there.

## Layout
```
main.go                     wiring: repository -> service -> HTTP, or demo
internal/domain/            VClock, Version, Reconcile, Quorum, errors
internal/hashring|merkle|gossip|bloom|skiplist|crc32|simnet/   building blocks
internal/repository/        ReplicaRepository + Store interfaces
    memory.go                 naive: a map, lost on crash
    durable.go, lsm/          commit log, memtable, SSTables, compaction
internal/service/           cluster membership, coordinator, handoff, anti-entropy
internal/transport/         HTTP
internal/demo/              narrated scenarios

main -> transport / demo -> service -> repository (interfaces) -> domain
                              \-> hashring, gossip, merkle, simnet
```

## Chapter concept -> code (under `internal/`)
| Concept | Where |
|---|---|
| Data partitioning, virtual nodes | `hashring/ring.go` |
| Replication across datacenters | `hashring/ring.go`: `Preference` |
| Quorum N/W/R, W+R>N | `service/coordinator.go`: `write`, `Get`; demo 3 |
| Vector clocks, conflicts | `domain/version.go`; demo 4 |
| Read repair | `service/coordinator.go`: `Get` |
| Gossip failure detection | `gossip/table.go`, `service/maintenance.go`; demo 5 |
| Sloppy quorum, hinted handoff | `service/coordinator.go`: `targets`; `service/maintenance.go`: `handoff` |
| Merkle trees | `merkle/merkle.go`, `service/antientropy.go`; demo 6 |
| CAP: partition | `simnet/network.go`; demo 7 |
| Write path | `repository/lsm/db.go`: `write`, `flush`; `wal.go` |
| Read path, Bloom filter | `repository/lsm/db.go`: `Get`; `sstable.go`; `bloom/bloom.go` |

## Built from scratch vs borrowed
**Hand-written:** hash ring and hash, vector clocks with dots, quorum
coordinator, gossip table, Merkle tree, skip list, Bloom filter, CRC-32, commit
log, SSTable format with sparse index, compaction.
**Borrowed:** `crypto/sha256` (never invent a secure hash), `encoding/json` and
`encoding/binary` (serialisation), `bufio`/`os` (files), `slices`/`maps`,
`math/rand/v2`, `net/http`.

**Reading order:** `domain/version.go`, `hashring/ring.go`,
`service/coordinator.go`, `gossip/table.go`, `service/maintenance.go`,
`merkle/merkle.go`, `service/antientropy.go`, then storage: `skiplist`,
`repository/lsm/{record,wal,db,sstable}.go`, `bloom`, and `demo/demo.go`.

## What real production does differently
- Cassandra does not use vector clocks: it keeps the value with the latest
  timestamp, and so depends on synchronised clocks
  ([docs](https://cassandra.apache.org/doc/stable/cassandra/architecture/dynamo.html)).
  It also uses gossip, and its hints expire after a window
  ([hints](https://cassandra.apache.org/doc/latest/cassandra/managing/operating/hints.html)).
- Nodes here share one process and one lock. There is no real RPC, and latency is
  a computed number.
- Each node's gossip view is real, but membership changes are announced to all at
  once and there are no seed nodes.
- Version histories are simplified. A counter in a clock is taken to cover all
  lower counters from that server, so a read that misses one sibling (possible
  with W+R<=N or lost messages) could overwrite it. Clocks are never trimmed.
- Deletes leave tombstones forever; real stores expire them after repair has had
  time to run.
- Adding a node copies data but does not remove it from the previous owners.
- Merkle trees are rebuilt on every sync, and compaction loads whole tables.
- The commit log is not fsynced per write by default (`lsm.Options.Sync`).

## Try to break it
1. In `durable.go`, make `Merge` overwrite instead of reconcile (last write wins)
   and run the tests.
2. Start with `-sloppy=false -w 3` and kill one node: which keys reject writes?
3. In `lsm/db.go`, swap the commit-log append and the memtable insert, and think
   about what a crash between them would now lose.
