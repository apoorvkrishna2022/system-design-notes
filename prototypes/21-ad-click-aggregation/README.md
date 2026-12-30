# tallyflow: ad click aggregation (chapter 21)

Inspired by stream processors such as Apache Flink reading from Apache Kafka:
event-time windows, watermarks, checkpoints and exactly-once output.

```
go run ./21-ad-click-aggregation            # narrated demo
go run ./21-ad-click-aggregation -serve     # HTTP on :8021
go test -race ./21-ad-click-aggregation/...
```

## Picture

```
 clicks -> Mapper (validate, route by ad) -> input log (partitions)
              |                                   |  one aggregator per partition
              v                                   v  dedup, 1-min windows, watermark
         raw store                     [offset + state + results] one atomic commit
              |                                   |
              +--> batch recalculation --compare--+--> Query: counts, top N (reduce)
```

## Layout

```
main.go              wiring only
internal/
  domain/            Click, Key, Row, Checkpoint, filters (imports no other layer)
  repository/        EventLog: MemoryEventLog;  RawStore: FileRawStore
                     AggregateStore: AtomicStore | SplitStore (broken on purpose)
  service/           mapper, aggregator, query/reduce, reconciliation
  transport/         HTTP API
  window/ topk/ commitlog/ checksum/ hashing/   building blocks
  loadgen/           repeatable traffic with delays and resends
  demo/              the narrated scenarios
```

Dependencies point inwards: `transport -> service -> repository -> domain`.

## Chapter concept -> code (paths under `internal/`)

| Concept | File / function |
|---|---|
| Raw vs aggregated data | `repository/eventlog.go`, `repository/aggregate.go` |
| Star-schema filters | `domain.Filters` |
| Map / aggregate / reduce | `service/mapper.go`, `aggregator.go`, `query.go` |
| Top N with a heap | `topk/heap.go`, `Query.TopAds` |
| Event time vs processing time | `domain.Click`, demo section 2 |
| Tumbling, hopping, sliding, session windows | `window/window.go` |
| Watermark, allowed lateness, corrections | `Aggregator.process` |
| Deduplication | `state.Seen` |
| Atomic commit of offset and result | `AtomicStore.Commit`, `commitlog` |
| Snapshots and recovery | `Aggregator.commit`, `NewAggregator` |
| Hot key: global-local aggregation | `Mapper.Route` |
| Reconciliation, Kappa-style replay | `service/reconcile.go` |
| Query API | `transport/http.go` |

## Built from scratch vs borrowed

**From scratch:** windows and watermark, deduplication, min-heap top-N, FNV
partitioning, CRC32 commit log, atomic checkpoint, map/reduce graph,
reconciliation.

**Borrowed:** `encoding/json` (record encoding), `math/rand/v2` (traffic),
`slices`/`maps`, `sync`, `net/http`, `os`.

**Suggested reading order:** `domain` -> `window` -> `service/mapper.go` ->
`service/aggregator.go` -> `repository/aggregate.go` -> `commitlog` ->
`topk` -> `service/query.go` -> `service/reconcile.go`.

## curl (with `-serve`)

```bash
B=http://127.0.0.1:8021
PAST=$(( ($(date +%s) - 120) * 1000 ))   # an event from 2 minutes ago
curl -X POST $B/v1/clicks -d "{\"ID\":\"a1\",\"AdID\":\"ad001\",\"Country\":\"US\",\"EventTime\":$PAST}"
curl -X POST $B/v1/clicks -d "{\"ID\":\"a1\",\"AdID\":\"ad001\",\"Country\":\"US\",\"EventTime\":$PAST}"  # resend
curl -X POST $B/v1/clicks -d "{\"ID\":\"a2\",\"AdID\":\"ad002\",\"Country\":\"IN\",\"EventTime\":$PAST}"
sleep 1
curl "$B/v1/ads/ad001/aggregated_count?last=5"            # 1, not 2
curl "$B/v1/ads/ad001/aggregated_count?last=5&filter=non_us"
curl "$B/v1/ads/popular_ads?count=2&window=5"
```
A click stamped "now" (omit `EventTime`) shows up only after its one-minute
window ends plus the 5s watermark delay.

## What real systems do differently

- Flink tracks progress with watermarks, drops late events by default, can keep
  windows open for an allowed lateness and route very late events to a side
  output. Here late events past the lateness are only counted, and
  reconciliation recovers them from raw data.
  [Streaming analytics](https://ci.apache.org/projects/flink/flink-docs-master/docs/learn-flink/streaming_analytics/)
- Flink reaches end-to-end exactly-once with distributed checkpoints and a
  two-phase commit with a transactional sink, because input, state and output
  live in different systems. We sidestep that by putting all three in one log
  record. [Overview](https://flink.apache.org/2018/02/28/an-overview-of-end-to-end-exactly-once-processing-in-apache-flink-with-apache-kafka-too/)
- We rewrite the whole
  state (including dedup ids) on every commit, so the commit log grows quickly
  and is never compacted.
- Aggregates live in a database such as Cassandra or an OLAP store, not a map.
- Simplified here: windows of one size (1 minute); top N is computed at query
  time instead of being materialised every minute; hot ads are listed by hand
  rather than detected; invalid events are only counted; no fraud filtering;
  the input log is in memory.

## Try / break

1. Delete the dedup case in `Aggregator.process` and watch billing drift.
2. In `Mapper.Route`, split hot ads with a random number instead of the click
   id: resent clicks can now be counted twice.
3. Set `AllowedLateness` to 2 minutes and see how much is still left for
   reconciliation.
