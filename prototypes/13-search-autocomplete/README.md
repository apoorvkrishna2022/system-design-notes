# prefixpond: search autocomplete (chapter 13)

A typeahead service: type a prefix, get the five most popular searches that start with it. English letters and spaces only.

```bash
cd prototypes
go run ./13-search-autocomplete            # narrated demo, about 2s
go run ./13-search-autocomplete -serve     # open http://127.0.0.1:8013
go test -race ./13-search-autocomplete/...
```

```bash
curl -i 'localhost:8013/api/suggest?q=tw'
curl -i -X POST localhost:8013/api/search -d '{"query":"twilight zone marathon"}'   # logged
curl -X POST localhost:8013/api/rebuild                       # or wait for the worker
curl -X POST localhost:8013/api/block -d '{"term":"twitch"}'  # filter layer
curl 'localhost:8013/api/suggest?q=tw'
```

A query searched once ranks far below the seeded ones. Repeat the `search` call a few thousand times, or type a prefix nothing else uses, to see it appear after a rebuild.

## Flow

```
search -> collector (sampling) -> append-only log
                                       |  every -rebuild interval
                              aggregator (time decay) -> frequency table -> Trie DB
                                                               |
                                                  build new trie -> atomic pointer swap
keystroke -> debounce -> browser cache -> trie node's cached top 10 -> filter -> 5 results
```

## Structure

```
main.go               wiring: repositories -> services -> HTTP, rebuild worker
internal/domain/      Suggestion, LogEntry, normalisation (imports nothing)
internal/repository/  QueryLog, TrieDB (serialised trie, or prefix table)
internal/service/     collect, aggregate, suggest, filter, cluster
internal/transport/   HTTP handlers and the web page
internal/demo/        narrated scenarios and synthetic traffic
internal/{trie,topk,shardmap}/   mechanisms
```

Dependencies point inwards: `transport -> domain` (it receives the service operations as functions from `main`), `service -> repository (interfaces) -> domain`.

## Chapter concept -> code

| Concept | Where |
|---|---|
| Trie with cached top-k per node, prefix cap | `internal/trie/trie.go`, `internal/domain`: `MaxPrefix` |
| Top-k by traversal (the slow way) | `trie.TopByTraversal`, `internal/topk` |
| Analytics log, aggregators | `internal/repository/querylog.go`, `internal/service/pipeline.go` |
| Workers rebuild; no per-query updates | `main.go` ticker, `service.Suggester.Rebuild` |
| Atomic swap (and the bad in-place way) | `internal/service/suggest.go`, `inplace.go` |
| Trie DB: document versus key-value | `internal/repository/triefile.go`, `prefixtable.go` |
| Filter layer and later physical removal | `service.Filter`, `Suggester.Publish` |
| Sharding and shard map manager | `internal/shardmap`, `internal/service/cluster.go` |
| Replication and failover | `internal/service/cluster.go` |
| Trending queries | `service.Aggregate` half-life |
| AJAX, debounce, browser caching | `internal/transport/web/index.html`, `Cache-Control` in `http.go` |

## Built from scratch vs borrowed

Built here: trie, top-k min-heap, traffic-balanced shard map, serialised trie format, decayed aggregation, sampling, filter, atomic-swap serving, replica routing.

Borrowed: `sync/atomic` (the swap itself), `encoding/binary` varints, `encoding/json`, `bufio`, `net/http`, `embed`, `math/rand/v2` (synthetic Zipf traffic).

Suggested reading order (under `internal/`): `domain`, `trie`, `topk`, `repository/repository.go`, `repository/querylog.go`, `service/pipeline.go`, `service/suggest.go`, `service/inplace.go`, `repository/triefile.go`, `repository/prefixtable.go`, `shardmap`, `service/cluster.go`, `transport`, `demo`.

## What real systems do

- Facebook's 2010 post [The Life of a Typeahead Query](https://engineering.fb.com/2010/05/17/web/the-life-of-a-typeahead-query/) describes a browser cache in front of a stateless aggregator that fans out to several leaf services and merges their ranked results. Results there are personalised, and late answers count as wrong answers.
- Google's [How autocomplete predictions work](https://blog.google/products/search/how-google-autocomplete-predictions-work/) says predictions come from real searches, take trending interest, language and location into account, and pass through policy filters.
- Here every shard and replica is an object in one process, and the HTTP server uses a single unsharded index; sharding appears in the demo and tests.
- A real shard map is adjusted as traffic shifts and stored in a coordination service. Tries are per language and region, and support Unicode.
- Log appends here are buffered and reach disk at the next rebuild, so a crash can lose the latest searches. That is usually acceptable for analytics.

## Try or break it

1. Set `cachedPerNode` to 5, block several popular terms, and count the results.
2. Run `-serve -rebuild 5s`, search one phrase repeatedly, and watch when it appears. Note that the browser may answer from its own cache for up to 60s.
3. In `shardmap.Key`, route on one letter instead of two and see how much worse the balance gets.
