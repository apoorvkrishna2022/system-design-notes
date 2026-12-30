# 14 - "ReelForge": upload, transcode and stream

Inspired by YouTube-style resumable uploads, Netflix's DAG-based chunked
encoding pipeline and HLS adaptive streaming. A teaching model; the codec is
fake and no real service is contacted.

## Run (from `prototypes/`)

```sh
go run ./14-video-platform            # narrated demo, about 3 seconds
go test -race ./14-video-platform/...
go run ./14-video-platform -serve     # http://127.0.0.1:8014 (change with -addr)
```

```sh
B=http://127.0.0.1:8014
go run ./14-video-platform -sample /tmp/sample.rawv
SIZE=$(wc -c < /tmp/sample.rawv | tr -d ' ')
curl -s -X POST $B/api/videos -d "{\"title\":\"demo\",\"size\":$SIZE}"   # id v1, see the ticket
# the next line repeats the POST with a second video and captures its URL (id v2):
U=$(curl -s -X POST $B/api/videos -d "{\"title\":\"demo\",\"size\":$SIZE}" |
    python3 -c 'import sys,json;print(json.load(sys.stdin)["uploadUrl"])')
split -b 65536 /tmp/sample.rawv /tmp/part.
curl -X PUT "$B$U&chunk=0" --data-binary @/tmp/part.aa
curl $B/api/videos/v2/upload                  # which chunks are missing?
curl -X PUT "$B$U&chunk=1" --data-binary @/tmp/part.ab
curl -X POST $B/api/videos/v2/complete
curl $B/api/videos/v2
curl $B/videos/v2/master.m3u8
curl $B/videos/v2/360p.m3u8
```

## Structure

```
main.go               wiring: repositories -> services -> handler or demo
internal/domain/      Video, UploadSession, errors (imports nothing)
internal/pqueue/      binary heap                         (mechanism)
internal/dag/         DAG scheduler, workers, backoff     (mechanism)
internal/presign/     HMAC pre-signed URLs                (mechanism)
internal/lru/         CDN edge cache                      (mechanism)
internal/media/       toy codec, GOP split, HLS manifest  (mechanism)
internal/repository/  Blob (Files), Video (Memory), Session (Memory | Blob)
internal/service/     Uploads, Pipeline, Platform, player and cost simulations
internal/transport/   HTTP handlers only
internal/demo/        narrated scenarios
```

Dependencies: `transport/demo -> service -> repository -> domain`; `service`
also uses the mechanism packages.

```
client --(1) create--> API --> metadata DB        [uploading]
client --(2) chunks, pre-signed URL--> blob store
client --(3) complete--> preprocessor: split on GOPs -> DAG -> workers
                              --> transcoded blobs + manifest
                              --> completion queue --> metadata [ready]
viewer <--(4) manifest, segments-- CDN (popular) / origin (long tail)
```

## Chapter concept -> code

| Concept | Where |
|---|---|
| Pre-signed URL | `presign/presign.go`, `transport/http.go` PUT handler |
| Parallel, resumable, chunked upload | `service/upload.go` |
| Containers, GOP alignment | `media/video.go` `SplitGOP` vs `SplitNaive` |
| DAG model, scheduler, priority queue, workers | `dag/`, `pqueue/`, `service/pipeline.go` |
| Temporary storage for retries | `Pipeline.Build` (`tmp/<video>/gop-N`) |
| Recoverable vs non-recoverable errors | `dag.Scheduler.Run`, `Permanent` |
| Completion queue and handler | `service/platform.go` |
| Streaming protocol, adaptive bitrate | `media/manifest.go`, `service/player.go` |
| CDN vs origin, long tail, cost | `service/delivery.go`, `lru/` |

## Built from scratch vs borrowed

**From scratch:** binary heap, DAG scheduler, retry with exponential backoff
and jitter, LRU cache, Zipf sampler, video container, manifest writer/parser,
ABR player, resumable upload protocol.

**Borrowed:** `crypto/hmac` + `crypto/sha256` (never hand-roll cryptography),
`net/http`, `encoding/*`, `sort.SearchFloat64s`.

## Reading order

`media/video.go` -> `service/upload.go` -> `presign/` -> `pqueue/` -> `dag/`
-> `service/pipeline.go` -> `service/platform.go` -> `media/manifest.go` ->
`service/player.go` -> `service/delivery.go`.

## What real production does differently

- Real codecs (H.264, VP9, AV1) on many machines; here frames are just shrunk
  and encode time is a sleep.
- The task queue is durable and workers are separate hosts with heartbeats.
  Here a crash of the process loses in-flight jobs; transcoding runs inside the
  `complete` request instead of asynchronously.
- Video metadata is a replicated database; here it is in memory.
- Upload goes to edge locations; DRM, encryption and watermarking are omitted.
- Real players also abandon a slow segment download and refetch a lower one.
  This one cannot, which is why it still stalls when bandwidth drops suddenly.
- CDN prices are tiered and negotiated. The origin price ($0.005/GB) and edge
  storage price are **assumptions** made for this model, not quotes.

## Try / break it

1. In `demo.go` make the `audio` task fail 4 times (`attempt <= 4`). The demo
   stops with "gave up after 4 attempts"; the video is now `failed`.
2. Set `SegFrames` to 24 or 960 and compare speed-up (parallelism vs overhead).
3. Change `OriginPerGB` to 0.03 and see the hybrid strategy stop paying off.

## Sources

- YouTube resumable upload protocol: https://developers.google.com/youtube/v3/guides/using_resumable_upload_protocol
- Netflix video encoding service on Cosmos (syndicated post): https://noise.getoto.net/2024/04/10/the-making-of-ves-the-cosmos-microservice-for-netflix-video-encoding/
- Netflix video processing rebuild (syndicated post): https://noise.getoto.net/2024/01/11/rebuilding-netflix-video-processing-pipeline-with-microservices/
