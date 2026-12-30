# RingRouter: a cache-cluster router (chapter 05)

Inspired by the client-side routing used with memcached clusters, where libraries
offer "ketama" style consistent hashing with many points per server
([AWS ElastiCache client guidance](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/BestPractices.LoadBalancing.html)).

```
go run ./05-consistent-hashing            # narrated demo (from prototypes/)
go run ./05-consistent-hashing -serve     # http://127.0.0.1:8005 draws the ring
go test -race ./05-consistent-hashing/...
```

```
request key --hash--> position on ring --clockwise--> first vnode --> cache node (LRU)
                                                                        | miss
                                                                        v
                                                                     database
```

## Try the server
```
curl 'http://127.0.0.1:8005/get?key=user:1'        # miss, then run again: hit
curl http://127.0.0.1:8005/ring                    # ownership per node
curl -X POST 'http://127.0.0.1:8005/nodes?name=cache-3&weight=2'
curl -X DELETE 'http://127.0.0.1:8005/nodes?name=cache-0'
curl http://127.0.0.1:8005/stats
```

## Layout
```
main.go                    wiring: repositories -> service -> handler, demo or -serve
internal/domain/           plain values (Spread, ClusterStats, Read, RingView)
internal/hashring/         hash functions, ring, modulo, rendezvous
internal/countmin/         count-min sketch (hot-key detector)
internal/workload/         key and Zipf traffic generator
internal/repository/       CacheRepository (LRU) and SourceRepository (fake database)
internal/service/          cache cluster, hot-key strategies, measurements
internal/transport/        HTTP handlers and the ring picture
internal/demo/             narrated scenarios

main -> transport / demo -> service -> repository (interfaces), hashring, countmin -> domain
```
This is mostly an algorithm prototype, so `domain` is tiny. There is a repository
layer because the cluster really does store data (node caches, the database).

## Chapter concept -> code (under `internal/`)
| Concept | Where |
|---|---|
| Rehashing problem (`hash % N`) | `hashring/modulo.go`; demo 1-2 |
| Hash ring, clockwise lookup | `hashring/ring.go`: `rebuild`, `search`, `Lookup` |
| Adding/removing servers, affected keys | `hashring/ring.go`: `Add`, `Remove`; `service/analysis.go`: `MovedFraction` |
| Virtual nodes, standard deviation | `hashring/ring.go`: `Ownership`; `service/analysis.go`: `SpreadOf`; demo 3 |
| Heterogeneous capacity | weight in `Ring.Add`; demo 4 |
| Choice of hash function | `hashring/hash.go`; demo 5 |
| Hotspots | `countmin/`, `service/hotspot.go`; demo 6 |
| Alternative to a ring | `hashring/rendezvous.go` |

## Built from scratch vs borrowed
**Hand-written:** FNV-1a and the MurmurHash3 finalizer, the ring and its binary
search, modulo and rendezvous routing, the LRU/TTL cache (own linked list),
count-min sketch, bounded-load walk, Zipf sampler.
**Borrowed:** `slices.SortFunc` (sorting is not the lesson), `math`, `math/rand/v2`
(random numbers), `net/http` and `encoding/json` (plumbing), `sync`.

**Reading order:** `hashring/hash.go`, `router.go`, `modulo.go`, `ring.go`,
`service/analysis.go`, `repository/lru.go`, `service/cluster.go`,
`countmin/countmin.go`, `service/hotspot.go`, `demo/demo.go`.

## What real production does differently
- The client gets the node list from configuration or discovery, and swaps in a new
  immutable ring; here one lock guards a mutable ring.
- All clients must use the same hash and vnode labelling or they disagree on owners.
  This prototype's labelling is its own and is not ketama wire compatible.
- Discord publishes its ring library, [ex_hash_ring](https://github.com/discord/ex_hash_ring).
- [Consistent hashing with bounded loads](https://research.google/blog/consistent-hashing-with-bounded-loads/)
  ([paper](https://arxiv.org/abs/1608.01350)) caps each server near the average. Here
  "in-flight requests" is approximated by a window of the last 1000 requests.
- The hot-key detector never decays its counts; real ones use time windows.
- The dynamo-style store in `../06-kv-store` uses a ring for data that cannot just
  be refetched, so it must replicate and move data.

## Try to break it
1. In `internal/demo/demo.go` section 3, try 2 vnodes and see which node is overloaded.
2. Make `SumHash` the default in `NewRing` and run the tests.
3. Set the bounded-load factor to `1.01`: load is nearly flat, watch the hit rate fall.
