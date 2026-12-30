# Content-Based Router

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/content-based-router`

**Problem.** Several processors handle payments. If each filters a broadcast itself, some payments are handled twice and some not at all.

```
payment --> [ router: ordered rules ] --> manual-review | upi-switch | sepa | card
                                      '-> unroutable (never dropped)
```

Files: `router.go` (rules as data, first match wins), `main.go`.

**Use when** the destination depends on the message and each message needs exactly one.

**Do not use when** there is one consumer, or consumers should decide for themselves (publish/subscribe with filters). Criticism: the router learns the business rules of everyone downstream and becomes a bottleneck for change, the "smart pipe" complaint about enterprise service buses.

**Idiomatic Go.** A `switch`, or a `[]struct{match func(Payment) bool; to string}`.

**Real systems.** [Content-Based Router](https://www.enterpriseintegrationpatterns.com/patterns/messaging/) in EIP, implemented by [Apache Camel](https://docs.redhat.com/en/documentation/red_hat_fuse/7.9/html/apache_camel_development_guide/introtoeip). `http.ServeMux` in the stdlib routes requests by method, host and path.

**Try breaking it.** Delete the `cards` rule and check where `p1` goes. Reorder the rules.
