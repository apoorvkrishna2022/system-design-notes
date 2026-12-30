# Service Layer

**Problem.** With several entry points, use-case rules get copied into handlers and jobs and drift apart.

    transport (HTTP handler, nightly job) -> service.Checkout -> repository.Shop -> domain
    main.go wires them; dependencies point one way.

Run: `go run ./design-patterns/data-access-and-enterprise/service-layer`

## When to use
More than one caller of a use case, or an operation spanning several repositories and side effects.

## When NOT to use / criticism
- A service that only forwards to a repository adds nothing.
- If all logic sits in services and entities are bare data, you have an "anemic domain model".
- Services named after nouns (`UserService`) tend to become dumping grounds.
- The demo notifies after persisting; a crash in between loses the email. Production uses an outbox.

## Idiomatic Go
A struct with methods taking `context.Context`, dependencies as small interfaces or funcs.

## Seen in real systems
Nearly every layered backend; gRPC service implementations are often a thin transport over one.
Source: [Fowler, Service Layer](https://martinfowler.com/eaaCatalog/serviceLayer.html)
