# snip: a URL shortener (chapter 8)

A small version of what services such as Bitly or TinyURL do: create a short code, redirect fast, count clicks.

```bash
cd prototypes
go run ./08-url-shortener                 # narrated demo, about 2s
go run ./08-url-shortener -serve          # http://127.0.0.1:8008 (add -redirect 301 to compare)
go test -race ./08-url-shortener/...
```

```bash
curl -i -X POST localhost:8008/api/v1/data/shorten \
     -d '{"longUrl":"https://en.wikipedia.org/wiki/URL_shortening","alias":"wiki"}'
curl -X POST localhost:8008/api/v1/data/shorten -d '{"longUrl":"https://example.com/sale","ttlSeconds":60}'
curl -i localhost:8008/wiki -H 'Referer: https://news.example'   # 302 + Location
curl -i localhost:8008/api/v1/wiki                               # the chapter's API shape
curl localhost:8008/api/v1/stats/wiki
# rate limit (5/s, burst 10): the later requests print 429
for i in $(seq 1 15); do curl -s -o /dev/null -w '%{http_code} ' -X POST localhost:8008/api/v1/data/shorten \
     -d '{"longUrl":"https://example.com/'$i'"}'; done; echo
```

## Flow

```
POST shorten -> rate limiter -> u:<url> exists? -> ID block -> scramble -> base62
                                                       |
                                  WAL append -> shard primary + replica

GET /code -> bloom filter -> LRU cache -> (single flight) -> shard -> 301/302
                                                               `--> queue -> analytics
```

## Structure

```
main.go                 flags; demo or server
internal/domain/        Link, Click, errors (imports nothing)
internal/repository/    interfaces + sharded store, naive URL index, counter, stats
internal/service/       shorten/redirect, ID blocks, hash strategy, analytics
internal/transport/     HTTP handlers
internal/app/           composition root shared by main and demo
internal/demo/          narrated scenarios
internal/{base62,hashfn,bloom,lru,singleflight,ratelimit,hashring,wal,ringqueue}/   mechanisms
```

Dependencies point inwards: `transport -> service -> repository (interfaces) -> domain`. Only `app` and `demo` name concrete repositories. `URLIndex` has two implementations, the racy `CheckThenActIndex` and the sharded store, so demo section 3 shows the swap.

## Chapter concept -> code

| Concept | Where |
|---|---|
| Base62 conversion | `internal/base62/base62.go`: `EncodeBase62` |
| "Sequential IDs are a security concern" | `internal/base62/base62.go`: `Scramble` |
| Unique ID generator | `internal/service/idgen.go`, `internal/repository/counter.go` |
| Hash + collision resolution | `internal/service/hashshortener.go` |
| Bloom filter | `internal/bloom/bloom.go` |
| Shorten and redirect flows | `internal/service/shortener.go`: `Shorten`, `Resolve` |
| 301 vs 302 | `internal/transport/http.go`; `internal/demo/demo.go`: `browser` |
| Cache, stampede, negative caching | `internal/lru`, `internal/singleflight`, `internal/service/shortener.go` |
| Rate limiter | `internal/ratelimit/ratelimit.go` |
| Sharding and replication | `internal/hashring`, `internal/repository/sharded.go` |
| Durability | `internal/wal/wal.go` |
| Analytics | `internal/service/analytics.go`, `internal/repository/stats.go` |

## Built from scratch vs borrowed

Built here: base62, the ID scrambler, CRC32, FNV-1a, bloom filter, LRU with TTL (own linked list), single flight, token bucket, range-allocating ID generator, consistent hash ring, write-ahead log, sharded/replicated KV store, ring-buffer event queue.

Borrowed: `net/http` (HTTP is plumbing here), `encoding/json` and `encoding/binary` (serialisation), `net/url` (URL parsing is easy to get subtly wrong), `math/bits` (128-bit multiply), `sync`, and `crypto/md5` in one comparison (never hand-roll cryptography; MD5 is also broken for security use).

Suggested reading order (all under `internal/`): `domain`, `repository/repository.go`, `service/shortener.go`, `base62`, `service/idgen.go`, `hashfn`, `bloom`, `lru`, `singleflight`, `ratelimit`, `hashring`, `wal`, `repository/sharded.go`, `service/analytics.go`, `ringqueue`, `transport`, `app`, `demo`.

## What real production does differently

- The database is a real replicated store. Replication is often asynchronous, so a replica can miss the newest links, and a replica is promoted when the primary dies. Here replication is synchronous and there is no promotion.
- Cache and rate limit counters are shared (for example in Redis). The bloom filter must be shared too: here it is local to one process.
- Click events go to a message queue. Bitly built the open source queue [NSQ](https://github.com/bitly/nsq); its [topology guide](https://nsq.io/deployment/topology_patterns.html) uses an API server publishing events instead of writing to the metrics system directly.
- Central ID issuing has precedent: Flickr's [ticket servers](https://code.flickr.net/2010/02/08/ticket-servers-distributed-unique-primary-keys-on-the-cheap/) handed out unique integers from databases.
- Long URLs are screened for malware and phishing, and users can report links.
- The WAL here does not fsync by default, so it survives a process crash but not a power failure.

## Try or break it

1. In `internal/demo/demo.go` section 2, change the code length from 3 to 5 and watch collisions vanish. Then work out when they return.
2. Replace `Ring.Shard` with `FNV64(key) % 4`, add a fifth shard, and count how many links can no longer be found.
3. Start with `-redirect 301`, open a short link twice in a real browser, and check the stats.
