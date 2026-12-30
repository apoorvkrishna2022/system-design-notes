# PinDrop - a proximity service (chapter 16)

Modelled on the "businesses near me" search of local-discovery apps, and on how
[Redis geospatial indexes](https://redis.io/docs/latest/commands/geosearch/)
let a server answer radius queries.

## Run

```sh
cd prototypes
go run ./16-proximity-service            # narrated demo
go run ./16-proximity-service -serve     # http://127.0.0.1:8016
go test -race ./16-proximity-service/...
```

```sh
curl 'http://127.0.0.1:8016/v1/search/nearby?latitude=37.7767&longitude=-122.4167&radius=500&limit=5'
curl 'http://127.0.0.1:8016/v1/search/nearest?latitude=0&longitude=-150&k=3'
curl -XPOST http://127.0.0.1:8016/v1/businesses -d '{"name":"Noodle Bar","category":"restaurant","location":{"lat":37.7767,"lon":-122.4167}}'
curl -XPOST http://127.0.0.1:8016/admin/sync      # new business becomes searchable only now
curl http://127.0.0.1:8016/v1/businesses/100001
curl -XDELETE http://127.0.0.1:8016/v1/businesses/100001
```

## Shape

```
              +--> LBS (read only, stateless to users) --> cell cache (LRU) --> geohash B+tree
client --> LB |        |                                                        quadtree (in memory)
              |        +--> details cache (LRU) --+
              +--> Business service (writes) --> primary DB --log--> sync --> LBS index
```

## Layout (repository pattern)

```
main.go                wiring only
internal/domain/       Business, Point, Box, Hit, errors, haversine
internal/repository/   BusinessRepository (memory) and SpatialIndex, with four
                       implementations: scan, lat/lon columns, geohash, quadtree
internal/service/      LBS (search, sync, caches), Businesses (owner CRUD)
internal/transport/    HTTP handlers
internal/geohash/  btree/  quadtree/  pqueue/  lru/     hand-written mechanisms
internal/demo/         narrated scenarios and data generator
```

Dependencies point inwards: `transport -> service -> repository -> mechanisms -> domain`.
The service receives its repositories through constructors, so you can hand it a
different index without touching it.

## Chapter concept -> code (paths under `internal/`)

| Concept | Where |
|---|---|
| Naive 2D search, one-dimensional indexes | `repository/spatial.go` `ScanIndex`, `ColumnIndex` |
| Database index (B-tree) | `btree/btree.go` |
| Geohash encode, decode, neighbours, radius -> length | `geohash/geohash.go` |
| Boundary problem | `repository/spatial.go` `WithinOwnCellOnly`, demo section 3 |
| Quadtree, k-nearest | `quadtree/quadtree.go` |
| (geohash, business_id) table | `repository/spatial.go` `GeohashIndex` |
| Cache by geohash, not coordinate | `service/search.go`, `lru/lru.go`, demo section 5 |
| Primary/replica lag, batch updates | `repository/business.go`, `service/search.go` `Sync` |
| Business CRUD and search API | `service/business.go`, `transport/http.go` |

## Built from scratch vs borrowed

Built: geohash, B+tree with range scans, quadtree and best-first kNN, binary
heap, LRU cache, haversine and bounding boxes.

Borrowed: `net/http` and `encoding/json` (plumbing, not the lesson), `math`,
`sync`, `math/rand/v2` (test data), Go maps.

Suggested reading order: `domain/geo.go`, `geohash/`, `btree/`,
`repository/spatial.go`, `pqueue/`, `quadtree/`, `lru/`,
`repository/business.go`, `service/`, `transport/`, `demo/`.

## What real production does differently

- The geospatial table lives in a database or Redis with read replicas, and
  lookups cross the network, so "rows examined" turns into I/O.
- Libraries such as [Google S2](https://s2geometry.io/) cover arbitrary regions
  with cells of mixed levels; S2 is not implemented here.
- The B+tree here never merges underfull nodes on delete; the quadtree never
  collapses empty quadrants (servers are rebuilt and rolled out in waves).
- No automatic radius expansion when too few results come back.

## Try / break

1. In `internal/geohash`, make `Cover` return only the centre cell and watch
   `go test ./16-proximity-service/...` fail.
2. Change `quadtree.LeafCapacity` to 10 or 1000 and compare nodes, memory and rows examined.
3. Run with `-n 1000000` and see which of the four methods grows with data size.

Reference for the geohash algorithm: <https://www.movable-type.co.uk/scripts/geohash.html>
(listed in the chapter).
