# Tickforge: a small stock exchange (chapter 28)

A limit order exchange built around the idea that made the
[LMAX architecture](https://martinfowler.com/articles/lmax.html) well known: one
thread applies a sequenced input log to in-memory state, and replicas that read
the same log stay identical. Sequence numbers and retransmission on the market
data side follow the idea of
[MoldUDP64](https://m.nasdaqtrader.com/content/technicalsupport/specifications/dataproducts/moldudp64.pdf).
The stock "ACME", users and money are made up.

```sh
cd prototypes
go run ./28-stock-exchange                                   # narrated demo
go run ./28-stock-exchange -serve -fix 127.0.0.1:9028        # HTTP :8028 + FIX
go test -race ./28-stock-exchange/...
```

```
 HTTP / FIX gateway -> sequencer -> command log (mmap)
   (HTTP rate limit)       |              |
                           v              v
                 core: risk -> funds -> matching   (warm standby replays the same log)
                           |
                        events -> executions (reporting)
                           \----> market data: L2, candles -> numbered feed
```

## Layout

```
main.go                  wiring only
internal/
  domain/                Command, Event, Order, errors (imports nothing)
  repository/            Book -> LinkedBook | SliceBook
                         CommandLog -> MmapLog | FsyncLog | MemoryLog
                         Accounts, Executions
  service/               core (risk + matching), sequencer, exchange, failover
  transport/             HTTP and FIX-over-TCP gateways
  skiplist/ ring/ fix/ marketdata/ ratelimit/   hand-written building blocks
  demo/                  wiring (world.go) and scenarios
```

Dependencies point inward: `transport -> service -> repository -> domain`.

## Chapter concept -> code (under `internal/`)

| Concept | Where |
|---|---|
| Order book: price levels, doubly linked lists, O(1) cancel | `repository/linkedbook.go`, `skiplist/` |
| Price-time (FIFO) matching | `service/core.go: place` |
| L1 / L2 / L3 views | `repository/book.go: Depth, Orders` |
| Risk limit, withheld funds | `service/core.go: reserve, settle` |
| Sequencer, gap refusal | `service/sequencer.go`, `core.go: Apply` |
| mmap event store | `repository/mmaplog.go`, `record.go` |
| Event sourcing and determinism | `service/core.go`, demo step 4 |
| Hot-warm failover, heartbeats, fencing | `service/failover.go` |
| Candles in a ring buffer, book rebuild | `marketdata/publisher.go` |
| Numbered feed with retransmission | `marketdata/feed.go` |
| Lock-free ring buffer, cache-line padding | `ring/ring.go` |
| Client gateway: FIX, REST, rate limit | `transport/`, `fix/`, `ratelimit/` |
| Reporting: execution history | `repository/executions.go` |

## Built from scratch vs borrowed

Built here: skip list, order book, SPSC ring, record format and CRC-32, memory
mapped log, FIX-style codec, token bucket, sequencing, failover, candles.
Borrowed: `syscall.Mmap` (the operating system's feature itself), `sync/atomic`,
`net`, `net/http`, `encoding/*`.

Reading order: `domain/`, `skiplist/`, `repository/linkedbook.go`,
`service/core.go`, `sequencer.go`, `repository/mmaplog.go`, `failover.go`,
`marketdata/`, `ring/`, `fix/`.

## Try the API

```sh
B=http://127.0.0.1:8028
curl -s -X POST $B/v1/order -d '{"user":"ana","symbol":"ACME","side":"sell","price_cents":10100,"quantity":50}'
curl -s -X POST $B/v1/order -d '{"user":"ben","symbol":"ACME","side":"buy","price_cents":10100,"quantity":20}'
curl -s "$B/marketdata/orderBook/L2?symbol=ACME&depth=5"
curl -s "$B/marketdata/candles?symbol=ACME"
curl -s "$B/execution?symbol=ACME"
curl -s -X POST $B/v1/order/cancel -d '{"user":"ana","symbol":"ACME","order_id":1}'
curl -s $B/v1/account/ben
```

Funded users: `ana`, `ben`, `cho`, `dev`, `eli`. Prices are integer cents. In
FIX messages the price tag (44) is also in cents.

## Honest notes on latency

Demo step 6 times log append plus matching on your machine. It leaves out the
network, gateway and market data, and tails include garbage collection and OS
scheduling, so treat it as a comparison between the three logs, not as an
exchange's latency. Step 8 usually shows a Go channel beating the hand-written
ring here: the ring's advantage needs a consumer spinning on a dedicated core,
and Go cannot pin one.

## What real production does differently

- Feeds use UDP multicast and a separate retransmission service; here delivery
  and loss are function calls.
- Heartbeats and failover are driven by the demo, not by timers. There is one
  in-process warm replica and no consensus to choose a leader.
- The log is one preallocated file (a million records in `-serve`) with no
  rotation or snapshots, and it is deleted when the server exits. mmap writes
  survive a process crash but not a power failure.
- FIX has no logon, sessions, heartbeats or resend, and no authentication
  anywhere: the user name in the request is trusted.
- No market orders, opening auction, self-trade prevention, circuit breakers,
  settlement or colocation.

## Things to try or break

1. In `service/core.go`, iterate the books with a Go map inside `place` (or read
   `time.Now()` for the trading day) and see whether the determinism tests notice.
2. In `service/failover.go: Send`, remove the `e.Seq > g.LastSeq` check and run
   the failover test.
3. In `ring/ring.go`, shrink `pad` to 0 bytes and compare step 8.
