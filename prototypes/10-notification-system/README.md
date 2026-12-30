# Courier: a notification system (chapter 10)

One service that other services call to reach users by push, SMS and email.
The third parties are fakes that fail on purpose.

**Real systems it takes ideas from**
- Firebase Cloud Messaging's [scaling and retry guidance](https://firebase.google.com/docs/cloud-messaging/scale-fcm): honour `retry-after` on 429, exponential backoff with jitter, do not retry 400/401/403/404.
- APNs answers [410 Unregistered](https://developer.apple.com/forums/thread/806522) for a dead device token, and the server should stop using it.
- Slack [gives every notification an id](https://slack.engineering/tracing-notifications/) and follows it through the whole flow.

## Run

From `prototypes/`:

```sh
go run ./10-notification-system              # narrated demo, a few seconds
go run ./10-notification-system -serve       # API on 127.0.0.1:8010
go test -race ./10-notification-system/...
```

## Words you need first

- **Device token**: the address Apple or Google gives one installed app on one phone. One user can have several.
- **Queue and worker**: the server drops a job in a queue and answers at once; workers take jobs out at their own pace.
- **Idempotent / dedup**: doing the same request twice has the same effect as once.
- **Dead-letter queue**: where a message goes when we stop trying, so a human can look.

## The flow

```
 trigger service                         (billing, shipping, cron)
       | POST + AppKey + HMAC signature
       v
 notification server:  validate -> load user (cache, then DB) -> render template
                       -> claim event id -> rate limit -> apply opt-outs
                       -> WRITE NOTIFICATION LOG (fsync) -> enqueue -> 202
       |
       +--> queue ios      -> workers -> fake APNs ----> phone
       +--> queue android  -> workers -> fake FCM  ----> phone
       +--> queue sms      -> workers -> fake SMS  ----> phone
       +--> queue email    -> workers -> fake mail ----> inbox
                                |  fail? retry later with backoff
                                |  token dead? delete it, dead-letter
                                +--> log "done" -> status + event counters
```

## Folders

```
main.go                 wiring only
internal/domain/        User, Device, Delivery, Template, errors (imports no other layer)
internal/repository/    one interface per kind of data + implementations
                        NotificationLog: FileLog | MemoryLog (bad)
                        DedupRepository: AtomicDedup | NaiveDedup (bad)
                        UserRepository:  MemoryUsers, wrapped by CachedUsers
                        Template, Status, Event repositories
internal/service/       Notifications (accept pipeline), Delivery (queues + workers)
internal/transport/     HTTP handlers and request signing
internal/queue/         broker with delayed redelivery, binary heap
internal/lru/           LRU cache with expiry
internal/ratelimit/     token bucket
internal/retry/         exponential backoff with jitter
internal/checksum/      CRC-32 for log records
internal/provider/      fake APNs / FCM / SMS / email
internal/demo/          the scenarios
```

Dependencies point one way: `main -> transport, demo -> service -> repository -> domain`.
The service sees only repository interfaces, so the demo can swap a good store
for a bad one and show the difference.

## Chapter concept -> code

| Chapter concept | Where |
|---|---|
| Contact info, device tokens, one user with many devices | `domain.User`, `repository/user.go`, `service/devices.go` |
| Caching user data | `CachedUsers` in `repository/user.go` |
| Accept pipeline, validation | `Notifications.Accept` in `service/notification.go` |
| Templates | `repository/template.go`, `service/render.go` |
| Opt-in / opt-out settings | step 6 of `Accept` |
| Rate limiting | `ratelimit/tokenbucket.go` |
| One queue per channel, workers | `service/delivery.go`, `queue/queue.go` |
| Retry with backoff | `retry/backoff.go`, `Delivery.deliver` |
| Dead-letter | `Delivery.deadLetter` |
| Deduplication by event id | `repository/dedup.go` |
| No data loss: notification log and recovery | `repository/log.go`, `Notifications.Recover` |
| Security (AppKey / AppSecret) | `transport/auth.go` |
| Queue monitoring | `Delivery.Depth`, `GET /v1/stats` |
| Event tracking | `repository/events.go`, `GET /t/open` |

## Try the server

The server seeds users `u0` to `u4`; its providers fail 20% of the time.
Sending requires a signature, so define a helper:

```sh
send() {  # usage: send '<json body>'
  TS=$(date +%s)
  SIG=$(printf '%s.%s' "$TS" "$1" | openssl dgst -sha256 -hmac demo-secret-not-for-production | awk '{print $NF}')
  curl -s -X POST http://127.0.0.1:8010/v1/notifications \
    -H "X-App-Key: demo-app" -H "X-Timestamp: $TS" -H "X-Signature: $SIG" -d "$1"
}
send '{"event_id":"order-1001","user_id":"u1","template":"order_shipped","data":{"order":"A-77"}}'
send '{"event_id":"order-1001","user_id":"u1","template":"order_shipped","data":{"order":"A-77"}}'  # 409 duplicate

curl -s 'http://127.0.0.1:8010/v1/status?id=order-1001/email/u1@example.test'
curl -s -X PUT 'http://127.0.0.1:8010/v1/users/u1/settings?category=orders&channel=email&enabled=false'
curl -s -X POST http://127.0.0.1:8010/v1/users/u1/devices -d '{"token":"ios-u1-ipad","platform":"ios_push"}'
curl -s -X PUT 'http://127.0.0.1:8010/v1/providers/sms?down=true'
curl -s 'http://127.0.0.1:8010/t/open?id=order-1001/email/u1@example.test'
curl -s http://127.0.0.1:8010/v1/stats
```

The server keeps its notification log in your temp directory and replays it at
start-up (the path is printed). So after a restart `order-1001` is still a
duplicate (409). Use a new `event_id`, or delete that file to start clean.

## Built from scratch vs borrowed

**Built here:** message queue with delayed retries, binary heap, LRU/TTL cache,
token bucket, backoff with jitter, append-only log with CRC-32 and replay,
dedup, template rendering.

**Borrowed:** `net/http` (plumbing, not the lesson), `encoding/json`, `sync`,
and `crypto/hmac` + `crypto/sha256` (never write your own cryptography).

**Reading order:** `domain/domain.go` -> `service/notification.go` ->
`service/delivery.go` -> `repository/log.go` -> `repository/dedup.go` ->
`queue/` -> `retry/` -> `ratelimit/` -> `lru/` -> `demo/demo.go`.

## What real production does differently

- The queue is Kafka, RabbitMQ or SQS, replicated on disk. Ours is memory only and leans on the log.
- The log is a replicated database. Ours is one file, never compacted, one fsync per request.
- Writing the log and publishing to the queue are two steps; a relay ("transactional outbox") republishes what was logged but never published. We only do that at restart.
- Dedup, rate limits and status live in a shared store such as Redis, so that many servers agree. Ours are per process: after a restart the rate limiter, delivery statuses and dead-letter list start empty.
- Real APNs and FCM speak HTTPS with their own credentials; an accepted message is still not proof the phone showed it.
- A rate-limited request is rejected here. Some systems delay or merge ("digest") it instead.
- Every endpoint needs authentication; here only sending does.

## Try to break it

1. In `demo/setup.go` set `MaxAttempts: 1` and see how many land in the dead-letter list.
2. In `service/notification.go` move the log write after the enqueue loop. What can a crash now lose?
3. In `-serve` mode take SMS down, send a `login_code` (`{"event_id":"c1","user_id":"u1","template":"login_code","data":{"code":"42"}}`), and watch `/v1/stats`.
