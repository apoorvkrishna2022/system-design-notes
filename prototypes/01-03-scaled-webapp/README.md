# Perch: one web app, grown stage by stage (chapters 1-3)

A tiny microblog that starts on one server and grows the way chapter 1 describes,
measuring every step. It is inspired by how read-heavy social products evolve:
look-aside caching as in Facebook's memcache paper and user-id based sharding as
described by Instagram. It is a teaching model, not a copy of either.

## Run

```sh
cd prototypes
go run ./01-03-scaled-webapp                      # narrated demo, about 10s
go run ./01-03-scaled-webapp -estimate            # chapter 2 calculator (Twitter example)
go run ./01-03-scaled-webapp -estimate -mau 10e6 -reads 20
go run ./01-03-scaled-webapp -serve               # http://127.0.0.1:8001
go test -race ./01-03-scaled-webapp/...
```

Server (start-up takes about 2s while the replicas sync):

```sh
U=http://127.0.0.1:8001
TOKEN=$(curl -s -d user=ann $U/login | sed 's/.*"Token":"\([^"]*\)".*/\1/')
curl -i -H "X-Token: $TOKEN" -d text=hello -d media=1 $U/posts   # note "LSN" in the reply
curl -i -H "X-Token: $TOKEN" $U/timeline/ann                     # X-Served-By rotates
curl -d name=web1 $U/admin/kill-web                              # session still works
curl $U/static/app.css                                           # through the CDN
curl $U/admin/stats
curl -X POST $U/admin/failover                                   # promote a replica
```

## The shape

```
 client -> GeoDNS -> [ DC: load balancer -> web1 web2 web3 (stateless) ]
   |                                          |      |        |
   +-> CDN (static files)              sessions   cache     queue -> thumbnail workers
                                                     |
                       hash(user) -> shard -> primary DB --log shipping--> replicas / other DC
```

Each "machine" has a fixed number of cores; a request holds a core for its cost
(web 4ms, DB read 4ms, DB write 5ms). Queueing for cores is what creates the
throughput ceilings and latencies you see. The costs are invented; the effects
are measured.

## Layout (repository pattern)

```
01-03-scaled-webapp/
  main.go                wiring only: repositories -> services -> handlers
  internal/
    domain/              Post, errors (imports nothing from the project)
    repository/          PostRepository: DB (one server, WAL), Cluster (replicas), Sharded
                         SessionRepository: Sessions
    service/             Microblog: login, publish, timeline
    transport/           Node (in-process server), HTTP API
    balancer/ lru/ queue/ hashring/ edge/ machine/ metrics/ capacity/   building blocks
    demo/                the narrated stages
```

Dependencies point inwards: `transport -> service -> repository interfaces -> domain`.
The service never knows whether it talks to one database or to shards of
replicated clusters; each demo stage just injects a different implementation.

## Concept -> code (paths under `internal/`)

| Chapter concept | File / function |
|---|---|
| Single server, DB separation, vertical vs horizontal | `demo/demo.go` `servers`, `machine/` |
| Load balancer, health checks, retry | `balancer/balancer.go` `LB.Do` |
| Stateless web tier | `repository/sessions.go`, `demo/demo.go` `statelessness` |
| Primary/replica, replication lag, read-your-writes | `repository/replicated.go` `follow`, `Cluster.Read` |
| Write-ahead log, checksums | `repository/db.go` `encodeRecord`, `ReadWAL` |
| Failover and data recovery | `repository/replicated.go` `Failover`, `Recover` |
| Cache-aside and invalidation | `service/microblog.go` |
| LRU, TTL, thundering herd | `lru/lru.go` |
| CDN, TTL, file versioning | `edge/cdn.go` |
| Message queue, ack, redelivery, dead-letter queue | `queue/queue.go` |
| Sharding, resharding, celebrity problem | `repository/sharded.go`, `hashring/`, `demo/demo.go` `sharding` |
| Multi data center, GeoDNS | `edge/geodns.go`, `demo/demo.go` `multiDC` |
| Metrics (latency percentiles) | `metrics/metrics.go` `Histogram` |
| Ch 2: QPS, storage, bandwidth, cache, servers, availability | `capacity/capacity.go` |

## Chapter 3: the 4-step framework applied to Perch

**1. Understand the problem and scope** (3-10 min). Questions and the answers assumed here:

- Features? Log in, post short text with optional media, view a user's latest posts. No follower feed (that is chapter 11).
- Scale? The chapter 2 numbers: 300M MAU, 50% daily, about 3.5k writes/s and 174k reads/s on average.
- Read/write mix? Read heavy (50:1 in the estimate).
- Consistency? Authors must see their own post at once; others may be a few seconds behind.
- Availability? Survive one server, one database or one data center failing.

**2. High-level design and buy-in** (10-15 min). Two flows:

- Publish: client -> LB -> web -> primary of the author's shard -> invalidate cache -> enqueue media job.
- Read: client -> LB -> web -> cache -> (miss) database.

Back-of-the-envelope (`-estimate`): about 356 web servers at peak, 55 PB of media in
5 years. So media belongs in object storage behind a CDN, and writes need shards.

**3. Deep dive** (10-25 min). The risky parts, each demonstrated: replication lag
(stage 5), cache invalidation and stampede (stage 6), shard key and hot users
(stage 9), failover and lost writes (stages 10-11).

**4. Wrap-up** (3-5 min).

- Bottleneck moves: DB first, then the web tier, then DB writes.
- Trade-offs: asynchronous replication gives fast writes but can lose the last ones; synchronous replication flips that. Cache gives speed at the price of staleness. Sharding gives write capacity at the price of joins and resharding.
- Next: consistent hashing for resharding (ch 5), ID generation (ch 7), feed fan-out (ch 11), monitoring and alerting (ch 20).

## Built from scratch vs borrowed

Hand-written: load balancer, LRU+TTL cache with request coalescing, write-ahead
log, log-shipping replication, failover and recovery, message queue, hash
function and consistent-hash ring, CDN edge cache, GeoDNS, latency histogram,
load generator, estimator.

From the standard library: `sync`, `time`, `os` (plumbing), `net/http` (only the
`-serve` front door), `crypto/rand` (session tokens must be unguessable),
`math/rand.Zipf` (to generate skewed test traffic), `sort.Search` (binary search).

**Reading order** (under `internal/`): `domain/post.go`, `repository/repository.go`,
`service/microblog.go`, `transport/node.go`, `balancer/`, `lru/`,
`repository/db.go`, `repository/replicated.go`, `queue/`, `hashring/`,
`repository/sharded.go`, `edge/`, then `demo/demo.go`, and `capacity/` for chapter 2.

## What real production does differently

- Servers are separate processes on a network. Here they are objects and goroutines, so there is no packet loss, partition or split brain.
- Failover is decided by a consensus system or a managed database with fencing, not one method call. Promoting while the old primary is still alive is the dangerous case.
- Recovering a dead primary's log can conflict with newer writes and needs application-level rules.
- Load balancers run in redundant pairs; DNS answers are cached by resolvers you do not control.
- A real WAL is fsynced before acknowledging; this one only hands bytes to the OS.
- The queue here lives in memory. A real broker persists and replicates messages.

## Try / break

1. In `internal/demo/demo.go` `replicas`, add `time.Sleep(100 * time.Millisecond)` before the
   "any replica" read and the post appears. Now raise the lag (40ms) to 2s and it is missing again.
2. Set the cache capacity to 10 or 200 in `caching` and compare hit rate and DB reads.
3. In `internal/demo/demo.go` `sharding`, change `hashring.New(n, 100)` to `hashring.New(n, 1)` and look at how uneven the shards become.

## References

- Instagram, Sharding and IDs: https://instagram-engineering.com/1cf5a71e5a5c
- Scaling Memcache at Facebook (NSDI '13): https://www.usenix.org/conference/nsdi13/scaling-memcache-facebook
