# 15 - "Tandem": file sync between devices

Inspired by Dropbox's published block-based sync design (4 MB content-hashed
blocks, separate block and metadata servers) and Google Drive's chapter design.
A teaching model only.

## Run (from `prototypes/`)

```sh
go run ./15-file-sync            # narrated demo, a couple of seconds
go test -race ./15-file-sync/...
go run ./15-file-sync -serve     # http://127.0.0.1:8015 (change with -addr)
```

```sh
B=http://127.0.0.1:8015
curl -X PUT "$B/files/notes.txt?base=0" -H 'X-User: asha' -d 'first draft'
curl "$B/poll?cursor=1&timeout=30s" -H 'X-User: asha' &     # waits...
curl -X PUT "$B/files/notes.txt?base=1" -H 'X-User: asha' -d 'second draft'   # ...wakes it
curl -i -X PUT "$B/files/notes.txt?base=1" -H 'X-User: asha' -d 'stale'       # 409 conflict
curl "$B/files/notes.txt?version=1" -H 'X-User: asha'
curl $B/revisions/notes.txt -H 'X-User: asha'
curl -i "$B/files/notes.txt?owner=asha" -H 'X-User: ravi'                     # 403
curl -X POST "$B/share?path=notes.txt&with=ravi" -H 'X-User: asha'
curl "$B/files/notes.txt?owner=asha" -H 'X-User: ravi'
curl -X DELETE "$B/files/notes.txt?base=2" -H 'X-User: asha'
```

`X-User` stands in for authentication and is **not secure**.

## Structure

```
main.go               wiring: repositories -> services -> handler or demo
internal/domain/      Ref, Version, Change, Upload, errors (imports nothing)
internal/chunker/     Fixed vs ContentDefined splitters   (mechanism)
internal/compress/    LZ77                                (mechanism)
internal/notify/      publish/subscribe for long polling  (mechanism)
internal/repository/  MetadataRepository (Memory | Journaled), BlockRepository (Tiered)
internal/service/     BlockServer (verify, encrypt, dedup), Sync (API server)
internal/client/      the device-side sync agent
internal/transport/   HTTP handlers only
internal/demo/        narrated scenarios
```

Dependencies: `transport/demo/client -> service -> repository -> domain`.

```
laptop (client) --1. Begin(block hashes)--> Sync (API) --> metadata + journal
                <-- which are missing ----
                --2. only those blocks --> BlockServer --> encrypted blocks (hot | cold)
                --3. Commit(base) ------->  compare-and-set; publish
phone  (client) <== long poll wakes ===== notify.Hub
                --4. fetch metadata, then only unknown blocks
```

## Chapter concept -> code

| Concept | Where |
|---|---|
| Block splitting | `chunker/chunker.go` |
| Delta sync | `service.Sync.Begin` (returns missing blocks), `client.Device.push` / `fetch` |
| Compression, then encryption | `compress/lz.go`, `service/blocks.go` |
| Block de-duplication per account | `service/blocks.go` `Put` |
| Metadata database, strong consistency | `repository/metadata.go` `Append` |
| Durability / recovery | `repository/journaled.go` |
| Pending then uploaded, resumable | `Sync.Begin` / `PutBlock` / `Commit` |
| Sync conflicts | `Sync.Commit`, `client.Device.resolve` |
| Notification service, long polling | `notify/hub.go`, `Sync.Poll` |
| Offline backup queue | the change journal + cursor, `ChangesSince` |
| Revisions, version limit, cold storage | `Sync.Version`, `Sync.Housekeep`, `repository/blocks.go` |
| Sharing and permissions | `Sync.Share`, `Sync.Block` |

## Built from scratch vs borrowed

**From scratch:** fixed and content-defined chunking (gear rolling hash), LZ77
compressor, pub/sub hub and long polling, write-ahead log and replay,
dedup, delta sync, conflict handling, tiering.

**Borrowed:** `crypto/sha256`, `crypto/aes` + GCM, `crypto/hmac` (never
hand-roll cryptography), `net/http`, `encoding/json`.

## Reading order

`chunker/` -> `compress/` -> `service/blocks.go` -> `repository/metadata.go` ->
`service/sync.go` -> `notify/` -> `client/device.go` -> `repository/journaled.go`.

## Simplifications and what real production does differently

- Blocks are ~4 KB here, not 4 MB, so that small files show the effect.
- The chapter has block servers do splitting, compression and encryption. Here
  the client splits and compresses (to save bandwidth) and the server encrypts;
  the `-serve` upload endpoint does all of it server-side.
- Deduplicating on the client's say-so is a known risk: here blocks are scoped
  to one account, and a non-owner must upload a block to prove they have it.
- Keys would come from a key management service; here the master key is random
  per run, so blocks cannot be read after a restart even though the metadata
  log replays. Pending uploads are kept in memory only.
- The journal scan is linear; real systems index it per namespace and shard it.
- Devices here are in-process objects calling the service directly, not over HTTP.
- Folders, rename detection and resolving sharing paths per recipient are omitted.

## Try / break it

1. In `main.go` swap the splitter for `chunker.Fixed{Size: 4 << 10}` and compare
   section 2. (Section 3 then compares fixed blocks with themselves: its row
   labelled "content-defined" is whatever splitter `main.go` passes in.)
2. In `service/sync.go` make `Poll` check before subscribing and reason about the lost wakeup.
3. In `service/sync.go` let non-owners skip the upload proof and run the theft test.

## Sources

- Dropbox, streaming file synchronization: https://dropbox.tech/infrastructure/streaming-file-synchronization
- Dropbox, Magic Pocket block storage: https://dropbox.tech/infrastructure/inside-the-magic-pocket
