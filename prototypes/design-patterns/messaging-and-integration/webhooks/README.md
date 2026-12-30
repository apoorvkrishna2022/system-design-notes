# Webhooks with Signatures

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/webhooks`

**Problem.** A webhook endpoint is a public URL. Without checks anyone can post "payment succeeded", and honest retries credit twice.

```
platform --POST body + X-Webhook-Signature: t=..,v1=HMAC(secret, t.body)--> merchant
   ^                                  verify -> check age -> dedup by event ID
   '---- non-2xx: wait (backoff + jitter), sign again, retry
```

Files: `signature.go` (sign, verify), `delivery.go` (receiver, retrying sender), `main.go`. The demo uses `net/http/httptest` on a local port. HMAC and SHA-256 come from `crypto/*`; the protocol around them is hand-written.

**Use when** another organisation needs to be told about events and cannot consume your broker.

**Do not use when** you control both ends and have a queue. Criticism: delivery is at-least-once and unordered, endpoints go down, and receivers need a way to reconcile (a list-events API). Senders must also block internal addresses in customer-supplied URLs (SSRF); this demo does not.

**Real systems.** Stripe-style `t=..,v1=..` headers with a 5-minute window, as described in [Hookdeck's Stripe verification guide](https://hookdeck.com/webhooks/stripe/verify). The header name and secret here are this demo's own.

**Production differences.** Deliveries are queued and retried for hours, failing endpoints are disabled, and the receiver answers 2xx quickly and processes asynchronously. Dedup and the credit must commit in one transaction (see `../idempotent-consumer`).

**Try breaking it.** Sign only the body, without the timestamp, and replay an old request with a new `t`.
