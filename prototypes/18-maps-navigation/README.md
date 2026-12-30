# RoadWeaver - maps and navigation (chapter 18)

Modelled on web map and turn-by-turn services. The routing tile hierarchy
follows the idea documented by the open-source engine Valhalla, which keeps
highways, arterials and local roads in separate
[tile levels](https://valhalla.github.io/valhalla/tiles). The roads here are
generated (a jittered 257x257 grid), not real map data.

## Run

```sh
cd prototypes
go run ./18-maps-navigation            # narrated demo
go run ./18-maps-navigation -serve     # http://127.0.0.1:8018 (clickable map)
go test -race ./18-maps-navigation/...
```

```sh
B=http://127.0.0.1:8018
curl "$B/v1/nav?user=maya&origin=harbor&destination=airport"
curl -XPOST "$B/v1/incidents?lat=13.0883&lon=77.5731"    # jam on her road: rerouted
curl "$B/v1/trip?user=maya"
curl "$B/v1/nav?origin=12.90,77.50&destination=stadium"
curl -XPOST $B/v1/locations -d '{"user":"u1","locs":[{"lat":12.9,"lon":77.5,"ts":100},{"lat":12.9018,"lon":77.5,"ts":160}]}'
curl -D - -o /dev/null $B/v1/tiles/12/2930/1898.svg      # run twice: X-Cache MISS then HIT
```

Landmarks: `harbor`, `airport`, `stadium`, `museum`. An incident only lists
trips whose routing tiles it touches, so the reply can be empty.

## Shape

```
phone --batched fixes--> Locations --> location table (user, ts)
                              \--> stream --> TrafficEstimator --> live speeds
                                                                     |
client --origin,destination--> Navigation --> hierarchical search <---+
                                   |               \--> routing tiles (files + LRU)
                                   +--> active trips (tile -> users) --> reroute
client --z/x/y--> Tiles --> CDN-like cache --> SVG
```

## Layout (repository pattern)

```
main.go               wiring only
internal/domain/      NodeID, Edge, Route, Sample, distance
internal/repository/  RoadRepository (memory | tiled files), TrafficRepository,
                      LocationRepository, ActiveRouteRepository (3 variants)
internal/service/     navigation, rerouting, incidents, ingestion, traffic, tiles
internal/transport/   HTTP and the map page
internal/routing/  pqueue/  lru/  binenc/  polyline/  tile/  stream/  mobile/  roadgen/
internal/demo/        wiring and scenarios
```

Dependencies point inwards: `transport -> service -> repository interfaces -> domain`.
`routing` sees the roads only through a one-method `Graph` interface.
`service/tiles.go` draws straight from the generated network (the offline
pipeline's input), not through a repository.

## Chapter concept -> code (paths under `internal/`)

| Concept | Where |
|---|---|
| Web Mercator, zoom levels, tile addresses | `tile/tile.go` |
| Vector tiles, level of detail, CDN caching | `service/tiles.go` |
| Road graph, routing tiles, hierarchy | `repository/roads.go` |
| Compact binary adjacency lists | `binenc/binenc.go`, `roads.go` `encodeTile` |
| Dijkstra, A*, hierarchical | `routing/routing.go` |
| Geocoding (toy table) | `service/navigation.go` `Geocode` |
| ETA with live traffic | `service/navigation.go` `Cost`, `repository/traffic.go` |
| Traffic from location streams | `service/locations.go`, `stream/stream.go` |
| Batched location updates, backoff | `mobile/batcher.go` |
| Write-heavy location table | `repository/locations.go` |
| Adaptive ETA and rerouting, affected users | `service/navigation.go` `OnTraffic`, `repository/routes.go` |
| Encoded polyline in the response | `polyline/polyline.go` |

## Built from scratch vs borrowed

Built: Web Mercator tiling and quadkeys, varint/zigzag/delta tile format,
routing-tile store, LRU cache, binary heap, Dijkstra, A*, bidirectional
hierarchical search, polyline encoding, stream log, batching with backoff.

Borrowed: `net/http`, `encoding/json` (also used to show the size the binary
format avoids), `math`, `os`, `sync`, `math/rand/v2`.

Suggested reading order: `domain/`, `pqueue/`, `routing/`, `binenc/`,
`repository/roads.go`, `service/navigation.go`, `service/locations.go`,
`repository/routes.go`, `tile/`, `demo/`.

## What real production does differently

- Real road data has one-way streets, turn restrictions and travel modes; this
  graph is two-way and driving only.
- Engines add preprocessing (for example contraction hierarchies) to make long
  queries far faster; that is not implemented here.
- ETA uses machine-learned models; here it is length / (speed x factor).
- Map matching is probabilistic; here a fix snaps to the nearest intersection.
- Jams expire in real systems. Here a slow segment stays slow until faster
  probes report.
- Alternative routes, ranking and push notification to phones are left out.
- The tiled repository still keeps the generated network in memory for
  nearest-node lookup (the geocoding index).

## Try / break

1. Change `routing.DefaultRadii` and rerun: watch work saved against route quality.
2. Make the A* heuristic over-estimate (divide by a smaller speed) and run the tests.
3. Remove the `(user, timestamp)` check in `repository/locations.go` and see
   duplicates after the lost reply.
