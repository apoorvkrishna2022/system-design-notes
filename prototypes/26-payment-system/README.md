# Tillbook: a payment backend (chapter 26)

A small model of how a PSP-based payment backend works, inspired by the public
behaviour of processors such as Stripe: idempotency keys, hosted payment tokens,
signed webhooks, retries, and reconciliation against a settlement file. It moves
no real money and talks to no real service.

```sh
cd prototypes
go run ./26-payment-system          # narrated demo
go run ./26-payment-system -serve   # API on 127.0.0.1:8026
go test -race ./26-payment-system/...
```

```
client --Idempotency-Key--> payment service --> [payment.execute queue] --> executor --> fake PSP
                                  ^                  retry / DLQ                          |
                                  +------------------- signed webhook --------------------+
                       [payment.succeeded topic] --> ledger (double entry, journal file)
                                                 \-> wallet (merchant balances)
          nightly: PSP settlement CSV  <-- reconcile -->  ledger  <-->  wallet
```

## Layout

```
26-payment-system/
  main.go                  wiring only: pick demo or -serve
  internal/
    domain/                Cents, Order, Txn, Charge, Mismatch, errors (imports nothing)
    repository/            one interface per aggregate + implementations
      ledger.go journal.go   LedgerRepository      -> FileLedger
      orders.go              OrderRepository       -> MemoryOrders
      wallet.go              WalletRepository      -> MemoryWallet
      idempotency.go         IdempotencyRepository -> MemoryIdempotency | CheckThenAct (racy)
      inbox.go               EventInbox            -> MemoryInbox
    service/               payment, payout, reconciliation
    transport/             HTTP handlers
    broker/ sim/ signature/ ratelimit/   hand-written building blocks
    psp/                   the fake external provider
    demo/                  wiring (world.go) and narrated scenarios
```

Dependencies point inward: `transport -> service -> repository -> domain`.
The service sees storage only through repository interfaces, and the provider
only through its own small `Gateway` interface.

## Chapter concept -> code

| Concept | Where (under `internal/`) |
|---|---|
| Amounts as strings, integer minor units, fee rounding | `domain/money.go` |
| Double-entry rule, reversal | `domain/ledger.go`, `repository/ledger.go` |
| Durability (write-ahead journal, CRC32, torn writes) | `repository/journal.go` |
| `Idempotency-Key`: racy vs atomic claim | `repository/idempotency.go` |
| Pub/sub to multiple receivers, retry queue, DLQ | `broker/broker.go` |
| Exponential backoff with jitter, `Retry-After` | `broker/broker.go: Backoff` |
| Order state machine, `ledger_updated` / `wallet_updated` | `service/payment.go` |
| PSP nonce dedup, hosted-page token, 3-D Secure delay, settlement | `psp/psp.go` |
| Webhook authenticity and replay protection | `signature/signature.go` |
| Pay-out flow, no overdraft | `service/payout.go` |
| Reconciliation and mismatch classes | `service/reconcile.go` |
| Stuck-payment monitor (polling) | `service/payment.go: PollStuck` |
| Rate limiting (token bucket) | `ratelimit/bucket.go` |

## Built from scratch vs borrowed

Built here: the scheduler's binary heap, the broker with retries and dead
letters, backoff, idempotency store, double-entry ledger, journal framing and
CRC32, webhook scheme, token-bucket limiter, reconciliation.

Borrowed: `crypto/hmac` and `crypto/sha256` (never write your own cryptography),
`encoding/json`, `encoding/csv`, `net/http`, `math/rand/v2`.

Reading order: `domain/`, `repository/ledger.go`, `repository/journal.go`,
`repository/idempotency.go`, `sim/`, `broker/`, `psp/`, `service/`,
`signature/`, `demo/demo.go`.

## Try the API

```sh
B=http://127.0.0.1:8026
BODY='{"checkout_id":"c1","card_token":"card_ok","payment_orders":[{"payment_order_id":"po1","seller_account":"alice","amount":"19.99","currency":"USD"}]}'
curl -s -X POST $B/v1/payments -H 'Idempotency-Key: abc' -d "$BODY"
curl -s -X POST $B/v1/payments -H 'Idempotency-Key: abc' -d "$BODY"   # same answer, one charge
sleep 3
curl -s $B/v1/payments/po1
curl -s $B/v1/ledger
curl -s $B/v1/wallets
curl -s -X POST $B/v1/payouts -d '{"id":"w1","seller":"alice","amount":"5.00"}'
curl -s -X POST $B/v1/reconcile
curl -s $B/v1/dlq
curl -s -X POST $B/webhooks/psp -H 'PSP-Signature: t=0,v1=00' -d '{}'   # rejected
```

`card_token` can be `card_ok`, `card_declined` or `card_3ds` (completes after 20
minutes of server time, so it stays pending).

## What real production does differently

- A relational database holds orders, idempotency keys and ledger, and the state
  change plus the outgoing event are committed together (transactional outbox).
  Here that is in memory, and only the ledger is journaled: restart `-serve` and
  orders are gone.
- The queue is a replicated log (Kafka or similar), not a heap in one process.
- Settlement files cover one day; the sample here covers all time, and
  reconciliation also checks fees, refunds, chargebacks and bank statements.
- Real Stripe retries webhooks for up to three days, does not guarantee event
  order, and may send duplicates. Its v1 API stores the first response per
  idempotency key (including 500s) for at least 24 hours. This prototype keeps
  keys forever and does not model expiry.
- PCI DSS, fraud scoring, currencies and FX are out of scope.

Sources: [Stripe webhooks](https://docs.stripe.com/webhooks),
[Stripe idempotent requests](https://docs.stripe.com/api/idempotent_requests).

## Things to try or break

1. In `service/payment.go: settle`, remove the "final states never change" guard and run
   the tests. Which duplicate slips through, and which layer still catches it?
2. In `broker/broker.go`, set `MaxAttempts = 2` and watch what reaches the dead-letter queue.
3. Change `recordWallet` to ignore the op id (call `Apply` with a fresh id each
   time), then make delivery happen twice and see reconciliation report it.
