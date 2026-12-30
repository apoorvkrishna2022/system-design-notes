# 23 - Distributed email service

A small Gmail-like webmail: two mail domains (`alpha.test`, `beta.test`) in one
process that exchange mail over real TCP with hand-written SMTP. Original toy;
not affiliated with any provider.

## Run

```sh
cd prototypes
go run ./23-email-service            # narrated demo, a few seconds
go run ./23-email-service -serve     # webmail on http://127.0.0.1:8023
go test -race ./23-email-service/...
```

Open http://127.0.0.1:8023 to watch bob's inbox update live, then:

```sh
B=http://127.0.0.1:8023
curl -s -X POST $B/v1/messages -d '{"from":"alice@alpha.test","to":["bob@beta.test"],"subject":"Hello","text":"see the notes","attachments":[{"filename":"n.txt","data":"aGVsbG8="}]}'
curl -s "$B/v1/folders?user=bob@beta.test"
curl -s "$B/v1/folders/inbox/messages?user=bob@beta.test&filter=unread"
ID=...   # email_id from the line above
curl -s "$B/v1/messages/$ID?user=bob@beta.test"
curl -s "$B/v1/messages/$ID/attachments/0?user=bob@beta.test"
curl -s -X PATCH "$B/v1/messages/$ID?user=bob@beta.test" -d '{"is_read":true}'
curl -s "$B/v1/search?user=bob@beta.test&q=from:alice+notes"
curl -s -X DELETE "$B/v1/messages/$ID?user=bob@beta.test"        # to trash; again = gone
curl -s "$B/v1/events?user=bob@beta.test&after=0"                # long poll
curl -s "$B/v1/threads/THREAD_ID?user=bob@beta.test"
```

Users: alice, carol @alpha.test; bob, dan @beta.test. There is no auth: `?user=`
is trusted, which a real service must never do.

## Picture

```
alpha.test                                               beta.test
 POST /v1/messages                                        SMTP server
   validate, rate limit, virus scan                         | verify signature, virus, spam
   attachments -> blob store                                v
   Sent copy -> metadata (partition by user)             metadata + search queue + blobs
   outgoing queue (journal + min-heap) --SMTP over TCP-->   |
        ^  retry with backoff / bounce                      v
                                                         pub/sub hub -> WebSocket / long poll
```

## Layout and dependency direction

```
main.go                wiring: repositories -> services -> handlers
internal/
  domain/              entities and errors
  repository/          MailRepository, SearchRepository, BlobRepository + implementations
  service/             send, inbound, delivery, mailbox, async indexer
  transport/           HTTP, WebSocket and long-poll endpoints
  lsm/                 storage engine: skip list, WAL, SSTables, bloom filter, compaction
  queue/ smtp/ websocket/ mime/ dns/ filter/ pubsub/ hashring/ hashfn/ timeid/
  demo/                narrated scenarios
```

`transport -> service -> repository interfaces -> domain`. `repository` uses
`lsm` and `hashring`; `main` plugs in the SMTP client, queue and hub.

## Chapter concept -> code (paths under `internal/`)

| Concept | Where |
|---|---|
| SMTP between servers, 4xx vs 5xx | `smtp/client.go`, `smtp/server.go` |
| MX lookup, email authentication | `dns/dns.go` |
| Base64 attachments, MIME | `mime/` |
| Sending flow, same-domain short circuit | `service/send.go` |
| Outgoing queue, exponential backoff, queue depth | `queue/`, `service/delivery.go` |
| Receiving flow, acceptance policy | `service/inbound.go` |
| Spam, virus, rate limiting | `filter/` |
| Metadata keyed by user, clustering order, timeuuid | `repository/mail.go`, `timeid/` |
| Read/unread denormalisation | `repository/mail.go` `folderKey` |
| Partitioning, consistency over availability, failover | `hashring/`, `repository/partition.go` |
| Attachment store and de-duplication | `repository/blob.go` |
| Conversation threads | `service/mail.go` `store` |
| Search: inverted index vs mailbox scan | `repository/search.go`, `service/indexer.go` |
| LSM tree | `lsm/` |
| Real-time push and long-poll fallback | `pubsub/`, `websocket/`, `transport/http.go` |

## Built from scratch vs borrowed

Built here: SMTP client and server, WebSocket handshake and framing, base64 and a
MIME subset, LSM tree (skip list, WAL, SSTables, bloom filter, compaction),
consistent hash ring, FNV-1a, durable delay queue (binary heap, journal,
backoff), token bucket, naive Bayes, Aho-Corasick, inverted index, pub/sub,
synchronous replication with manual failover.

Borrowed: `net` (TCP), `net/http` and `encoding/json` (API plumbing), `sync`,
`os`, `slices`/`sort`, `encoding/binary`, and vetted crypto only:
`crypto/ed25519` (signatures), `crypto/sha256` (content addresses), `crypto/sha1`
(required by the WebSocket handshake), `crypto/rand`.

Reading order: `domain` -> `service/send.go` -> `queue` -> `smtp` ->
`service/inbound.go` -> `repository/mail.go` -> `lsm/skiplist.go`, `bloom.go`,
`lsm.go` -> `repository/partition.go` -> `repository/search.go` -> `pubsub`,
`websocket`.

## What real production does differently

- Retries span days, not milliseconds. RFC 5321 says the give-up time generally
  needs to be at least 4-5 days ([RFC 5321](https://rfc-editor.org/rfc/rfc5321)).
  Postfix doubles the interval between attempts and by default keeps mail queued
  for 5 days ([oqmgr man page](https://bazaar.launchpad.net/~ubuntu-branches/ubuntu/vivid/postfix/vivid-proposed/revision/1/html/oqmgr.8.html), older release).
- Gmail is reported to run on Google's own distributed storage, including
  [Spanner](https://cloud.google.com/blog/products/databases/spanner-modern-columnar-storage-engine);
  see the [Bigtable paper](https://www.usenix.org/legacy/events/osdi06/tech/chang/chang_html/index.html)
  for the wide-column, LSM-style model used here.
- WebSocket servers also handle ping/pong, fragmentation and close codes
  ([RFC 6455](https://www.rfc-editor.org/rfc/rfc6455)).
- SMTP uses TLS and authentication; authentication is SPF, DKIM and DMARC with
  real DNS. SPF is not shown because everything is 127.0.0.1.
- Replication and failover need consensus to avoid two leaders.
- Also omitted: auth, POP/IMAP, IP reputation and warm-up, user feedback loops,
  blob garbage collection, queue journal truncation, multi-datacentre.

## Try breaking it

1. In `queue/retry.go`, remove the doubling and watch the attempts while beta is
   down.
2. In `repository/partition.go`, acknowledge writes when only the leader is up
   (availability over consistency), then fail over and count what was lost.
3. In `service/inbound.go`, call `m.Mail.Add` with a fresh Message-Id each time
   and watch redeliveries duplicate.
