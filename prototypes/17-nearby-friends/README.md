# WhereAbout - nearby friends (chapter 17)

Modelled on the live "friends near you" feature of social and messaging apps:
phones report their position, a server pushes it to the friends who are close.
A published real-world relative is the topic-based pub/sub behind Meta's
[Bladerunner](https://www.eecg.utoronto.ca/~stumm/Papers/Barber-sosp-21.pdf)
(it is not a description of this feature). The design here follows the chapter.

## Run

```sh
cd prototypes
go run ./17-nearby-friends            # narrated demo
go run ./17-nearby-friends -serve     # http://127.0.0.1:8017 (map page, open two tabs)
go test -race ./17-nearby-friends/...
```

With the server running (keep the two streams in separate terminals):

```sh
B=http://127.0.0.1:8017
curl -XPOST "$B/v1/friends?user=alice&friend=bob"
curl -N "$B/sse?user=alice&lat=37.77&lon=-122.42"
curl -N "$B/sse?user=bob&lat=37.78&lon=-122.41"
curl -XPOST "$B/v1/location?user=bob&lat=37.775&lon=-122.42"   # alice's stream updates
curl "$B/v1/history?user=bob"
curl "$B/v1/stats"
curl -XPOST "$B/admin/node?name=pubsub-2&up=false"              # kill a pub/sub node
curl -XPOST "$B/admin/drain?server=ws-A"                        # graceful removal
```

## Shape

```
phone <==WebSocket==> ws-A --publish user:alice--> pubsub-1 | pubsub-2 | pubsub-3
phone <==WebSocket==> ws-B <--subscribed to friends' channels--+    ^
                        |                                          |
                        +--> location cache (TTL)      service discovery + hash ring
                        +--> history (append only)
```

## Layout (repository pattern)

```
main.go               wiring only
internal/domain/      Loc, Event, Message, distance
internal/repository/  FriendRepository (memory), LocationRepository (TTL cache),
                      HistoryRepository (append-only file)
internal/service/     ConnServer (subscribe, filter, push) and Deployment (load balancer)
internal/transport/   HTTP, WebSocket, SSE, map page
internal/pubsub/  hashring/  queue/  websocket/  geohash/  clock/    mechanisms
internal/demo/        wiring of the whole system and the scenarios
```

Dependencies point inwards: `transport -> service -> repository interfaces -> domain`.

## Chapter concept -> code (paths under `internal/`)

| Concept | Where |
|---|---|
| Persistent connection (WebSocket) | `websocket/websocket.go`, `transport/http.go` `ws` |
| SSE alternative | `transport/http.go` `sse` |
| Periodic location update flow | `service/connserver.go` `Update` |
| Client initialisation | `service/connserver.go` `Connect` |
| Distance filter (5 miles) | `service/connserver.go` `offer` |
| Pub/sub channel per user | `pubsub/node.go` |
| Sharding channels, consistent hashing | `hashring/hashring.go` |
| Service discovery, resubscription | `pubsub/discovery.go`, `connserver.go` `Rebalance` |
| Location cache with TTL | `repository/locations.go` |
| Location history | `repository/history.go` |
| Add/remove friend, 5000 cap | `service/deployment.go`, `repository/friends.go` |
| Draining stateful servers | `service/connserver.go` `Drain` |
| Random nearby person (geohash channels) | `geohash/geohash.go`, `connserver.go` `Update` |

## Built from scratch vs borrowed

Built: WebSocket handshake and framing, pub/sub broker, bounded drop-oldest
queue, hash function and consistent hash ring, service discovery with leases,
TTL cache with a min-heap, geohash.

Borrowed: `net` / `net/http` (TCP and HTTP parsing), `crypto/sha1` (the
WebSocket handshake requires it), `crypto/rand`, `encoding/*`, `sync`.

Suggested reading order: `domain/`, `queue/`, `pubsub/node.go`, `hashring/`,
`pubsub/discovery.go`, `repository/`, `service/connserver.go`, `websocket/`,
`transport/`, `demo/`.

## What real production does differently

- Pub/sub, cache and history are separate clusters (the chapter suggests Redis
  and Cassandra); here they are in one process, so no network partitions.
- Heartbeats are pushed by nodes to etcd/ZooKeeper; here they are polled.
- A real load balancer health-checks servers; phones reconnect with backoff.
- No authentication: anyone can claim any user name. Run it on loopback only.
- The WebSocket code has no fragmentation, extensions or idle pings.
- "Nearby" is checked against the last location the server holds; a friend who
  stops reporting expires from the cache but no event is pushed to phones.

## Try / break

1. Make `Queue.Push` block when full and run the demo: it hangs in section 7,
   because one silent phone stalls delivery for everyone on that server
   (stop it with Ctrl-C).
2. Delete the `n.Boot() == old.boot` check in `Rebalance` and run the tests.
3. Set `vnodes = 1` in `hashring` and watch the moved percentage become erratic.
