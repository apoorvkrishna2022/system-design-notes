# Hexagonal / Clean Architecture

**Problem.** When HTTP, SQL and vendor SDKs are woven into business rules, you cannot test the rules or replace the parts.

     driving adapters            core                  driven adapters
      transport.HTTP --\                          /--> repository.Memory
                        > port.Payments           |
      transport.CLI  --/    service --> domain ---+--> gateway.Alpha / Beta
                               |                  /    (implement port.Repository
                               +--> port ---------      and port.Processor)

    Imports point inward: adapters -> port/domain <- service. arch_test.go enforces it.

Run: `go run ./design-patterns/data-access-and-enterprise/hexagonal`
Read: `internal/domain`, `port`, `service`, then the adapters, then `main.go` (the only wiring).

## Mapping the names
Clean Architecture: entities = `domain`, use cases = `service`, interface adapters = `transport` / `gateway` / `repository`, frameworks = `net/http`. Onion architecture draws the same dependency rule. Layered architecture differs: there business code often depends on the data layer.

## When to use
Long-lived services with real rules and several integrations or entry points.

## When NOT to use / criticism
Small CRUD services drown in interfaces, mappers and indirection. One adapter per port "just in case" is speculative. Ports that copy a vendor's API are not ports.

## Simplifications
The service holds one lock across the vendor call (throughput limit, single process only). If the process dies after `Charge` and before `Save`, the retry relies on the processor's idempotency (Alpha keeps it in memory).

## Idiomatic Go
Skip the `port` package: declare each interface in the consuming package. Structural typing means adapters need not import it.

Source: [Hexagonal architecture](https://en.wikipedia.org/wiki/Hexagonal_architecture_(software)) (Alistair Cockburn's ports and adapters)
