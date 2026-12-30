# Ambassador

**Problem.** An app you cannot or do not want to change calls unreliable remote services with no retries, timeouts or circuit breaker.

    app --localhost--> [ambassador: timeout, retry+backoff, breaker] --network--> provider

Run: `go run ./design-patterns/distributed-and-microservices/ambassador`

**Use when** many apps in different languages need the same outbound behaviour.

**Do not use when** a client library in your one language does the job, or an extra hop is too slow. Criticism: retries hidden from the app can multiply load and repeat non-idempotent calls, so this one retries GET only.

**Simplified here.** No jitter on backoff; after the cooldown the breaker lets every request through instead of a single half-open probe.

**Idiomatic Go.** A custom `http.RoundTripper` wrapping `http.DefaultTransport`.

**Seen in.** <https://learn.microsoft.com/en-us/azure/architecture/patterns/ambassador>.
