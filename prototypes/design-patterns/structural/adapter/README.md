# Adapter

Run from `prototypes/`: `go run ./design-patterns/structural/adapter`

**Problem.** You integrate two payment SDKs. One wants integer paise, the other a decimal string; one reports failure as a string, the other as a numeric code. If checkout handles that itself, every new provider edits checkout, and a unit slip charges 100x.

```
checkout --> payment.Processor (target: what we want)
                  ^                    ^
          CentPayAdapter       DecimalBankAdapter
                  |                    |
          vendors.CentPay      vendors.DecimalBank   (cannot edit)
```

Read: `internal/vendors`, then `internal/payment`, then `main.go`.

**Use when** you must plug code you do not control (vendor SDK, legacy system) into an interface you do control.

**Do not use when** you own both sides: change one. Common criticism: stacks of adapters hide a model mismatch, and a lowest-common-denominator interface can lose vendor features (refunds, 3-D Secure).

**Idiomatic Go.** Declare a small interface at the consumer. A function type with a method (`ProcessorFunc`) adapts a func with no struct at all.

**Seen in.** `http.HandlerFunc` adapts a function to `http.Handler`; `strings.NewReader` adapts a string to `io.Reader`. At service scale the same idea is the [Anti-Corruption Layer](https://learn.microsoft.com/azure/architecture/patterns/anti-corruption-layer): a facade or adapter layer between subsystems with different semantics, at the price of latency and one more thing to run.

**Simplified:** two-decimal currencies only; no idempotency keys, which any real charge call needs.
