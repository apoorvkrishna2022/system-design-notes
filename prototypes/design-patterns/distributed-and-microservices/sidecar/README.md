# Sidecar

**Problem.** Every service, in every language, needs the same TLS/auth/logging/metrics code, and some cannot be modified.

    +---------- same host / pod -----------+
    |  client -> [sidecar] -> localhost app |
    +---------------------------------------+

Run: `go run ./design-patterns/distributed-and-microservices/sidecar`

**Use when** you run many services, often polyglot, and want one implementation of platform concerns.

**Do not use when** you have a few services in one language: a library or middleware is cheaper. Criticism: extra process, memory and latency per instance.

**Sidecar vs ambassador.** Sidecar is the general idea of a co-located helper (here: inbound). An ambassador is a sidecar specialised in the service's OUTBOUND calls.

**Simplified here.** The sidecar is a second HTTP server in the same process; in production it is a separate process or container, and the app listens only on localhost.

**Idiomatic Go.** Plain middleware, if you own the code.

**Seen in.** Envoy is commonly deployed this way in service meshes. <https://learn.microsoft.com/en-us/azure/architecture/patterns/sidecar>.
