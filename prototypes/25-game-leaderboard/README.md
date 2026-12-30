# PodiumDB - a real-time game leaderboard (chapter 25)

Modelled on leaderboards built with
[Redis sorted sets](https://redis.io/docs/latest/develop/data-types/sorted-sets/),
which pair a hash table with a skip list. The structure is implemented here by
hand.

## Run

```sh
cd prototypes
go run ./25-game-leaderboard                    # narrated demo (-n players, default 300000)
go run ./25-game-leaderboard -serve             # http://127.0.0.1:8025
go test -race ./25-game-leaderboard/...
```

With the server running (`-sign` plays the trusted game server):

```sh
B=http://127.0.0.1:8025
SIG=$(go run ./25-game-leaderboard -sign 'match-1,mary,1')
curl -XPOST $B/v1/scores -H "X-Signature: $SIG" -d '{"match_id":"match-1","user_id":"mary","points":1}'
curl $B/v1/scores                 # top 10
curl $B/v1/scores/mary            # my rank
curl $B/v1/scores/mary/around     # 4 above and below
curl $B/v1/percentiles
```

Run the POST twice: the second reply says `"duplicate":true`. Restart the
server and the board is rebuilt from the wins log in your temp directory
(`-data` changes the path).

## Shape

```
game server --signed win--> service --1--> wins log (source of truth)
                               |---2----> leaderboard (hash map + skip list)
player --top / rank / around--> service --> leaderboard
                                    \----> profile cache (LRU)
```

## Layout (repository pattern)

```
main.go               wiring only
internal/domain/      Entry, Win, errors
internal/repository/  Leaderboard interface: NaiveTable, SortedSet, RangeSharded,
                      HashSharded, Replicated; WinRepository (file); UserRepository
internal/service/     signature check, idempotency, monthly boards, rebuild, percentiles
internal/transport/   HTTP API
internal/skiplist/  hashslot/  lru/     hand-written mechanisms
internal/demo/        scenarios
```

Dependencies point inwards: `transport -> service -> repository interfaces -> domain`.
The service is given a board factory, so any `Leaderboard` implementation works.

## Chapter concept -> code (paths under `internal/`)

| Concept | Where |
|---|---|
| Relational ORDER BY / COUNT(*) | `repository/naive.go` |
| Skip list with spans (rank in O(log n)) | `skiplist/skiplist.go` |
| ZADD, ZINCRBY, ZREVRANK, ZREVRANGE | `repository/sortedset.go` |
| Server-authoritative scores | `service/leaderboard.go` `Sign`, `Submit` |
| Monthly tournaments | `service/leaderboard.go` `Board` |
| Ties: shared rank, earlier first | `skiplist.Key.Before`, `repository/repository.go` |
| Around a user | `service/leaderboard.go` `Around` |
| Fixed range partitions | `repository/rangesharded.go` |
| Hash slots, scatter-gather, k-way merge | `hashslot/`, `repository/hashsharded.go` |
| Replica and failover | `repository/replicated.go` |
| Rebuild from the wins table | `repository/wins.go`, `service` `Rebuild` |
| Percentile job | `service/leaderboard.go` `Percentiles` |
| Caching top users' details | `lru/lru.go`, `service` `named` |

## Built from scratch vs borrowed

Built: skip list with spans, sorted set, CRC16 hash slots, range and hash
sharding, heap-based k-way merge, replication backlog, append-only log with
torn-tail recovery, LRU cache.

Borrowed: `crypto/hmac` and `crypto/sha256` (never invent your own), `net/http`,
`encoding/json`, `sync`, `slices.SortFunc` (only in the deliberately naive table).

Suggested reading order: `repository/naive.go`, `skiplist/`,
`repository/sortedset.go`, `service/`, `repository/rangesharded.go`,
`hashslot/`, `repository/hashsharded.go`, `demo/`.

## What real production does differently

- Redis is a separate single-threaded server reached over the network, with its
  own persistence; the shards here are objects in one process.
- The wins log is not fsync'd per write, so a power cut can lose recent wins.
- Real clusters move hash slots between nodes online; here the node count is fixed.
- The signing secret is a constant for the demo. Use a secret manager, TLS and
  authentication for the read API.
- DynamoDB-style storage (the chapter's alternative) is not built; the write
  sharding it needs is the same scatter-gather shown with `HashSharded`.

## Try / break

1. Set `branch = 2` or `branch = 1000000` in `skiplist` and compare hops and timings.
2. Remove one span update in `Insert` and run the skiplist test.
3. In `RangeSharded`, use width 10 and see most players pile into the last shard.
