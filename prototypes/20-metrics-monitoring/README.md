# watchtower: metrics monitoring and alerting (chapter 20)

Inspired by Prometheus with Alertmanager (pull collection, label-based time
series, pending/firing alerts) and Facebook's Gorilla (compression).

```
go run ./20-metrics-monitoring            # narrated demo
go run ./20-metrics-monitoring -serve     # HTTP on :8020
go test -race ./20-metrics-monitoring/...
```

## Picture

```
 targets /metrics --pull (hash ring picks the collector)--\
 batch jobs / agents --UDP push, token--------------------> queue --> TSDB (WAL, index, chunks)
                                                                       |
                  dashboards <-- query service (LRU cache) <-----------+
                                        ^
                        rule evaluators-+--> manager (dedup, group, silence)
                                                --> outbox --> pager/email (retry)
```

## Layout

```
main.go              wiring, and the self-monitoring server loop
internal/
  domain/            Labels, Sample, Point, Alert, Notification... (imports no other layer)
  repository/        SeriesRepository: NaiveStore | CompressedStore | DurableStore
                     OutboxRepository: FileOutbox;  TargetRepository: MemoryTargets
  service/           scraping, push, query, rule evaluation, alert manager
  transport/         HTTP API, HTTP scraper, UDP push
  gorilla/ invindex/ hashring/ lru/ queue/ exposition/ querylang/ checksum/   building blocks
  channel/           fake notification providers
  demo/              the narrated scenarios
```

Dependencies point inwards: `transport -> service -> repository -> domain`.

## Chapter concept -> code (paths under `internal/`)

| Concept | File / function |
|---|---|
| Data model: name + labels | `domain` (`Labels`) |
| Line protocol | `exposition.ParseLine` |
| Pull model, `up` as health check | `service.Scraper` |
| Service discovery | `repository.MemoryTargets` |
| Consistent hashing of targets | `hashring` |
| Push model, allow-list, client-side aggregation | `service.PushReceiver`, `service.Agent` |
| Queue between collection and storage | `queue.Drain` |
| Why a time-series store | `repository/naive.go` vs `repository/compressed.go` |
| Timestamp and value compression | `gorilla/chunk.go` |
| Label index, low cardinality | `invindex`, `CompressedStore.append` |
| Write-ahead log | `repository/durable.go` |
| Downsampling and retention (7d raw, 30d 1m, 1y 1h) | `CompressedStore.Compact` |
| Query language, query service, cache | `querylang`, `service/query.go`, `lru` |
| Alert rules: pending, firing, resolved | `service/rules.go` |
| Dedup, grouping, silences, retry, at-least-once | `service/notify.go` |

## Built from scratch vs borrowed

**From scratch:** Gorilla bit stream and codec, inverted index, hash and hash
ring, queue, WAL and CRC32, downsampling, text-format and query parsers, query
evaluation, LRU/TTL cache, alert state machine, grouping and backoff.

**Borrowed:** `math/bits` (counting zero bits), `net`, `net/http`,
`encoding/json` (WAL labels, outbox, API), `crypto/subtle` (constant-time token
comparison), `sort`/`slices`, `sync`.

**Suggested reading order:** `domain` -> `gorilla` -> `invindex` ->
`repository` -> `queue` -> `service/collect.go` -> `querylang` ->
`service/query.go` -> `service/rules.go` -> `service/notify.go`.

## curl (with `-serve`)

The server scrapes its own `/metrics` every 2s.

```bash
B=http://127.0.0.1:8020
curl $B/metrics
curl -X POST $B/push --data-binary 'cpu_load{instance="web-1"} 0.95'
sleep 6; curl -G $B/query --data-urlencode 'q=cpu_load > 0.8'
sleep 10; curl -X POST $B/push --data-binary 'cpu_load{instance="web-1"} 0.95'
sleep 6; curl $B/alerts            # HighCPU firing, pager notified
curl -G $B/query --data-urlencode 'q=sum by (job) (rate(scrapes_total[1m]))'
curl -X POST -H 'Authorization: Bearer demo-admin-token' "$B/silences?alertname=HighCPU&minutes=10"
curl -X POST "$B/silences?alertname=HighCPU&minutes=10"   # 403 without the token
```

## What real systems do differently

- Prometheus groups samples into two-hour blocks with a WAL in front of the
  in-memory head block, compacts blocks in the background and reports about 1-2
  bytes per sample. Its storage docs do not describe downsampling; the tiers
  here follow the chapter.
  [Storage](https://prometheus.io/docs/prometheus/latest/storage/)
- Its alerting rules decide what is firing; a separate Alertmanager handles
  silencing, inhibition, rate limiting and notification.
  [Alerting rules](https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/)
- The Gorilla paper introduced this delta-of-delta and XOR compression for an
  in-memory time-series database; our bucket widths are chosen for millisecond
  timestamps and are not a byte-for-byte copy of its format.
  [Paper](https://www.vldb.org/pvldb/vol8/p1816-teller.pdf)
- Simplified here: the postings index is never cleaned up when series expire;
  the WAL is never truncated, so it grows and a restart replays everything; only
  raw data is compressed, not rollups; silences and alert timers live in memory;
  alert group state is rebuilt after a restart; rate() does not extrapolate.

## Try / break

1. Set `For: 0` in the demo rule and watch the one-sample blip page someone.
2. Change `GroupBy` to `{"alertname", "instance"}` and count notifications.
3. Give the "noisy float" series values rounded to one decimal and compare
   bytes per sample.
