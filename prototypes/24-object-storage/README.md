# 24 - "Vault": a miniature S3-like object store

Inspired by S3-style object APIs, Facebook's Haystack/f4 (packing small blobs
into large files, then Reed-Solomon for warm data) and Backblaze's published
erasure-coded vaults. A teaching model, not a reimplementation of any of them.

## Run (from `prototypes/`)

```sh
go run ./24-object-storage            # narrated demo, a couple of seconds
go test -race ./24-object-storage/...
go run ./24-object-storage -serve     # http://127.0.0.1:8024 (change with -addr)
```

```sh
B=http://127.0.0.1:8024
curl -X PUT "$B/photos?versioning=on&policy=ec"
curl -X PUT $B/photos/cats/1.txt -d 'meow'
curl -i $B/photos/cats/1.txt                 # ETag, X-Version-Id, X-Nodes-Read
curl "$B/photos?prefix=cats/&limit=10"

curl -X POST "$B/_admin/kill?node=node-0a"   # repeat for a few nodes
curl -i $B/photos/cats/1.txt                 # X-Reconstructed: was parity used?
curl -X POST $B/_admin/repair
curl -X POST "$B/_admin/revive?node=node-0a"

# multipart
ID=$(curl -s -X POST "$B/photos/big?uploads" | sed 's/.*:"\(.*\)"}/\1/')
E1=$(curl -s -X PUT "$B/photos/big?uploadId=$ID&partNumber=1" -d 'hello ' | sed 's/.*:"\(.*\)"}/\1/')
E2=$(curl -s -X PUT "$B/photos/big?uploadId=$ID&partNumber=2" -d 'world' | sed 's/.*:"\(.*\)"}/\1/')
curl -X POST "$B/photos/big?uploadId=$ID" -d "[\"$E1\",\"$E2\"]"
curl $B/photos/big

curl -X DELETE $B/photos/cats/1.txt          # adds a delete marker
curl -X POST $B/_admin/gc
```

## Structure

```
main.go                  wiring: repositories -> services -> handler or demo
internal/domain/         Bucket, Version, Policy, errors (imports nothing)
internal/erasure/        GF(256) + Reed-Solomon          (mechanism)
internal/checksum/       CRC-32C                         (mechanism)
internal/hashring/       consistent hashing with racks   (mechanism)
internal/repository/     BlobRepository (SegmentStore | FilePerBlob)
                         ObjectRepository (ShardedObjects | ScatterGather)
                         Bucket / Upload / Placement repositories
internal/cluster/        simulated data-node machines (rack, up/down)
internal/service/        DataStore (routing, placement, repair), Objects (API logic, GC)
internal/transport/      HTTP handlers only
internal/demo/           narrated scenarios
```

Dependencies point downwards: `transport/demo -> service -> cluster ->
repository -> domain`; mechanisms depend on nothing.

```
client -> transport -> service.Objects --+--> Object/Bucket repositories (metadata)
                                         +--> service.DataStore -> 6 racks x 3 nodes
                                                                   each: one BlobRepository
```

## Chapter concept -> code

| Concept | Where |
|---|---|
| Metadata store vs data store | `repository/metadata.go` vs `service/datastore.go` |
| Upload order (data first, then metadata) | `service/objects.go` `Put` |
| Small objects packed into big files, object mapping | `repository/segment.go` (naive twin: `fileperblob.go`) |
| Placement, consistent hashing, failure domains | `hashring/ring.go` `Place` |
| Replication vs erasure coding | `service/datastore.go` `Put`, `Get` |
| Reed-Solomon over GF(256) | `erasure/` |
| Checksums | `checksum/crc32c.go`, `SegmentStore.read` |
| Node loss recovery and scrubbing | `DataStore.repair` |
| Versioning, delete markers | `Objects.commit` / `Delete` |
| Sharding, listing table vs scatter-gather, pagination | `repository/metadata.go` |
| Multipart upload, ETags | `service/objects.go` |
| Lazy delete, GC, compaction | `Objects.GC`, `DataStore.sweep`, `SegmentStore.Compact` |
| Durability "nines" | `service/durability.go` |

## Built from scratch vs borrowed

**From scratch:** GF(256) arithmetic, Reed-Solomon (Cauchy matrix +
Gauss-Jordan inversion), CRC-32C, FNV-1a based ring hash, consistent hash ring,
segment file format, compaction, mark-and-sweep, sharding, sorted listing.

**Borrowed:** `crypto/md5` (ETag compatibility only, not a security measure),
`crypto/rand` (IDs), `net/http`, `encoding/*`, `slices`/`sort`.

## Reading order

`erasure/gf256.go` -> `erasure/reedsolomon.go` -> `checksum/` ->
`repository/segment.go` -> `hashring/` -> `service/datastore.go` ->
`repository/metadata.go` -> `service/objects.go` -> `demo/demo.go`.

## What real production does differently

- The cluster map is replicated with Paxos/Raft; here it is a mutex-guarded map.
- Metadata and each node's index are durable databases. Here **both live in
  memory**, so restarting `-serve` forgets all objects; only segment bytes reach
  disk (without fsync). Rebuilding an index from record headers is not implemented.
- Replicas and shards are written in parallel over a network; here sequentially.
- Large objects are striped and streamed; here a whole object is in memory.
- GC uses grace periods and incremental scans instead of briefly blocking writers.
- There is no authentication or IAM. Do not expose it.
- Durability numbers assume independent disk failures, so they are optimistic.

## Try / break it

1. Change `domain.Erasure` to 4+2 and watch the overhead change in step 1. Step 4
   kills four shards, more than 4+2 tolerates, so the demo stops there with an error.
2. Remove the rack limit in `hashring.Place`, then run the service tests.
3. Replace the Cauchy entries in `reedsolomon.go` with all ones: the exhaustive
   erasure test fails because not every k x k submatrix is invertible.

## Sources

- S3 object integrity and multipart ETags: https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html
- f4 warm BLOB storage summary: https://blog.acolyer.org/2014/12/16/f4-facebooks-warm-blob-storage-system/
- Backblaze Reed-Solomon: https://www.backblaze.com/blog/Reed-Solomon
- ShardStore (S3 storage node) paper: https://www.cs.utexas.edu/%7Ebornholt/papers/shardstore-sosp21.pdf
