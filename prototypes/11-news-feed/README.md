# Ripple: a news feed (chapter 11)

A Twitter/Instagram-like home feed: publish a post, and followers see it, newest
first. The interesting question is **when** the work of building a feed is done.

**Real systems it takes ideas from:** Twitter's home timeline (Raffi Krikorian's
talk, [InfoQ](https://www.infoq.com/presentations/Twitter-Timeline-Scalability/)).
The "push for most, pull for very popular accounts" split is as summarised by a
[third-party write-up](https://dev.to/gabrielanhaia/twitters-fanout-strategy-at-scale-the-trade-off-most-designs-miss-55oa),
not a primary source.

## Run

From `prototypes/`:

```sh
go run ./11-news-feed            # narrated demo, a few seconds
go run ./11-news-feed -serve     # API on 127.0.0.1:8011
go test -race ./11-news-feed/...
```

## Words you need first

- **Fan-out on write (push):** when you post, copy the post id into every follower's feed.
- **Fan-out on read (pull):** store the post once; collect it when a follower opens the app.
- **Hydration:** turning a list of post ids into posts with authors and counts.
- **Cursor:** "give me posts older than this one", used instead of page numbers.

## How it fits together

```
 publish --> Post DB (sharded by author) --> fan-out queue --> workers
                                   |                              | insert id
                celebrity? skip ---+                              v
                                                     NEWS FEED CACHE (ids only)
 read --> feed ids + pull celebrity ids --> k-way merge --> hydrate
                                             (content, social graph,
                                              action and counter caches)
```

## Folders

```
main.go                 wiring only
internal/domain/        Post, FeedItem, errors (imports no other layer)
internal/repository/    Post (sharded, plus caching wrapper), Graph (plus cache),
                        Feed cache, Counters (atomic | naive)
internal/service/       publish, fan-out workers, feed reading (depends on repository interfaces)
internal/transport/     HTTP and auth tokens
internal/hashring, idgen, lru, singleflight, ratelimit, queue, merge   mechanisms
internal/demo/          the scenarios
```

Dependency direction: `main -> transport, demo -> service -> repository -> domain`.

## Chapter concept -> code

| Chapter concept | Where |
|---|---|
| Publish API, retrieval API, `auth_token` | `transport/http.go` |
| Fan-out on write / read / hybrid | `Strategy` in `service/service.go`, `Read` in `service/read.go` |
| Message queue and fan-out workers | `queue/queue.go`, `Feed.work` |
| News feed cache stores ids only, with a limit | `repository/feeds.go` |
| Content cache with a hot tier | `repository/cachedposts.go` |
| Social graph cache | `CachedGraph` in `repository/graph.go` |
| Action cache and counter cache | `repository/counters.go` |
| Friend list, muted friends | `repository/graph.go`, `hydrate` |
| Database sharding, consistent hashing | `repository/posts.go`, `hashring/ring.go` |
| Time-ordered ids, reverse chronological order | `idgen/snowflake.go`, `merge/kway.go` |
| Rate limiting posts | `ratelimit/slidingwindow.go` |

## Reading the demo table

`writes/normal` is below 40 (the number of friends) because feeds are only
updated for users who have one, that is, recently active users. The
`modelled` column is **not measured**: it multiplies the counted store calls by
assumed round-trip times. The counts themselves are real, but cover only post,
feed and graph calls: like counters and the mute list are left out.

The table also flatters push. Here every pulled author costs one database query.
A real system would cache each author's recent post ids and ask the shards in
parallel, so pull would be slower than push, but by much less than shown.

## Try the server

```sh
TOKEN=$(curl -s 'http://127.0.0.1:8011/v1/login?user=user1' | sed 's/.*"auth_token":"\([^"]*\)".*/\1/')
curl -s -H "Authorization: Bearer $TOKEN" 'http://127.0.0.1:8011/v1/me/feed?limit=3'
curl -s -H "Authorization: Bearer $TOKEN" -d 'content=hello world' http://127.0.0.1:8011/v1/me/feed
curl -s -H "Authorization: Bearer $TOKEN" -d 'user=user5' http://127.0.0.1:8011/v1/me/follow
# next page: add &cursor=<next_cursor>; like: POST /v1/posts/<id>/like
```

`/v1/login` needs no password; it is there only so you can experiment.

## Built from scratch vs borrowed

**Built here:** consistent hash ring and its hash function, LRU cache, request
coalescing, Snowflake ids, blocking queue with backpressure, k-way heap merge,
sliding-window rate limiter, every store.

**Borrowed:** `net/http`, `encoding/json`, `sync`, `slices` (binary search), and
`crypto/hmac` for tokens.

**Reading order:** `domain` -> `service/service.go` -> `service/read.go` ->
`repository/feeds.go` -> `merge` -> `repository/cachedposts.go` ->
`singleflight` -> `hashring` -> `demo/demo.go`.

## What real production does differently

- Feeds live in replicated cache clusters and posts in sharded databases; here everything is one process.
- The graph does not fit in one map, and fetching millions of followers is done in pages.
- Calls to different shards run in parallel; the model in the demo adds them up one after another.
- Most large feeds are ranked by a model, not strictly by time.
- Media goes to object storage and a CDN; only links are in the post.

## Try to break it

1. Set `CelebrityAt` very high in `demo/world.go`: what happens to `writes/star`?
2. Suppose `service/read.go` read the old posts first and only then created the
   cached feed with them. Which post could be lost?
3. In `service/service.go` delete the `celebrity` map and use the live follower count instead. Now imagine enough
   people unfollow a star to drop it below the threshold (there is no unfollow
   here): which posts vanish from feeds?
