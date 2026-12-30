# Message Translator

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/message-translator`

**Problem.** Every consumer parses every provider's format, so the same bugs (float money, forgotten format) repeat everywhere.

```
alpha (JSON, cents)    --\
beta  (JSON, "19.99")  ---> translator --> PaymentEvent (canonical) --> ledger, email, ...
gamma (pipe-delimited) --/
```

Files: `translator.go` (one function per format, validation at the edge), `main.go`.

**Use when** you integrate systems whose formats you do not control.

**Do not use when** you own both ends and can share a schema. Criticism: a canonical model tends to grow into the union of every provider's fields, and translation can lose information, so keep the raw message for audit.

**Idiomatic Go.** A function per format with the same signature, or a type with `UnmarshalJSON`.

**Real systems.** [Message Translator, Normalizer and Canonical Data Model](https://www.enterpriseintegrationpatterns.com/patterns/messaging/) in EIP. It is the message-level cousin of the Adapter pattern and the Anti-Corruption Layer in the [Azure catalog](https://learn.microsoft.com/en-us/azure/architecture/patterns/). In the stdlib, `database/sql/driver` implementations translate vendor wire formats into common Go types.

**Try breaking it.** Add a `delta` translator. Note that nothing else changes.
