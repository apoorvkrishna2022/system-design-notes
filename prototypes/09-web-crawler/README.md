# fieldmouse: a polite web crawler (chapter 9)

A small search engine crawler in the style of the Mercator design, crawling a fake web that lives inside the same process. It never touches the real internet.

```bash
cd prototypes
go run ./09-web-crawler            # narrated demo, a few seconds
go run ./09-web-crawler -serve     # http://127.0.0.1:8009
go test -race ./09-web-crawler/...
```

```bash
curl -X POST localhost:8009/crawl                  # polite crawl, returns statistics
curl localhost:8009/pages                          # stored URLs and copyright hits
curl -X POST 'localhost:8009/crawl?frontier=fifo'  # the naive frontier
curl -X POST 'localhost:8009/crawl?traps=off'      # watch the spider traps eat the crawl
curl localhost:8009/site/shop.test/robots.txt      # browse the fake web
curl localhost:8009/site/news.test/
```

## Flow

```
seeds -> URL frontier [front queues: priority | back queues: one host each | heap]
              |
         robots.txt -> DNS cache -> download (timeout)
              |
         content seen? (SHA-256, SimHash) -> modules (archive, monitor, images)
              |
         extract links -> trap limits -> URL seen? -> back to the frontier
```

## Structure

```
main.go               flags; demo or server
internal/domain/      Task, Page, Stats, Snapshot (imports nothing)
internal/repository/  Frontier (Mercator, FIFO), SeenSet (exact, bloom), fingerprints, content and checkpoint files
internal/service/     crawl loop, dedup, trap limits, modules, checkpoint, recrawl
internal/transport/   HTTP handlers
internal/app/         composition root
internal/demo/        narrated scenarios
internal/fakeweb/     the generated internet and name server
internal/{heap,queue,hashfn,bloom,simhash,htmlparse,robots,urlnorm,hashring,dnscache}/   mechanisms
```

Dependencies point inwards: `transport -> app -> service -> repository (interfaces) -> domain`. Only `app` and `demo` pick concrete repositories.

## Chapter concept -> code

| Concept | Where |
|---|---|
| BFS crawl loop | `internal/service/crawler.go`: `Run`, `handle` |
| URL frontier: priority and politeness | `internal/repository/mercator.go` |
| The naive FIFO | `internal/repository/fifo.go` |
| robots.txt | `internal/robots` |
| DNS resolver and cache | `internal/dnscache`, `internal/fakeweb`: `DNS` |
| Short timeout | `service.Config.Timeout` |
| Content seen? | `internal/service/dedup.go`, `internal/simhash`, `internal/repository/fingerprints.go` |
| URL extractor | `internal/htmlparse` |
| URL filter, spider traps | `internal/urlnorm`, `internal/service/trap.go` |
| URL seen? and bloom filter | `internal/repository/seen.go`, `internal/bloom` |
| Robustness: checkpoint and resume | `internal/service/checkpoint.go`, `internal/repository/files.go` |
| Consistent hashing across machines | `internal/hashring` (demo section 9 only) |
| Extensibility | `internal/service/modules.go` |
| Freshness | `internal/service/recrawl.go` |

## Built from scratch vs borrowed

Built here: binary heap, FIFO queue, the frontier, robots.txt parser and wildcard matcher, HTML tokenizer, SimHash with banded lookup, bloom filter, the 64-bit hash, consistent hash ring, DNS cache, checkpointing.

Borrowed: `crypto/sha256` (never hand-roll cryptography), `net/url` (RFC URL resolution is long and unrelated to the lesson), `net/http` (server only), `encoding/json`, `sync`, `context`, `math/rand/v2`.

Suggested reading order (under `internal/`): `domain`, `repository/repository.go`, `service/crawler.go`, `heap`, `queue`, `repository/mercator.go`, `repository/fifo.go`, `robots`, `urlnorm`, `service/trap.go`, `htmlparse`, `hashfn`, `simhash`, `service/dedup.go`, `repository/fingerprints.go`, `bloom`, `service/checkpoint.go`, `service/recrawl.go`, `fakeweb`, `demo`.

## What real systems do

- The frontier design with front queues for priority, back queues each holding one host, and a heap of next-allowed times is described in Manning, Raghavan and Schutze, [Introduction to Information Retrieval, "The URL frontier"](https://nlp.stanford.edu/IR-book/html/htmledition/the-url-frontier-1.html). The original crawler is described in [Heydon and Najork, "Mercator"](https://www.cs.washington.edu/education/courses/454/13wi/papers/mercator.pdf). A large frontier lives mostly on disk; here it is all in memory.
- robots.txt behaviour follows [RFC 9309](https://www.rfc-editor.org/rfc/rfc9309). The parser here is a subset (no percent-encoding normalisation, no redirect handling or caching lifetime for robots.txt itself).
- Real crawlers run across many machines, render JavaScript, filter spam, respect `ETag` and `Last-Modified` to avoid re-downloading, and keep the seen sets in disk-backed stores.
- Checkpoints here rewrite the whole state; production appends changes to a log.
- The naive FIFO run also ignores robots.txt, so that one comparison shows both bad habits.

## Try or break it

1. In `internal/app`, set `Workers` to 1 and then 32. Which limits the crawl speed, workers or politeness?
2. In `internal/simhash`, remove the `counted` check and rerun the tests: repeated boilerplate makes different pages look identical.
3. Set `HostBudget` to 10 and see which honest pages are lost.
