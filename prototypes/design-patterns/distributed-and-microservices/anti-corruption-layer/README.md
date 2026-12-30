# Anti-corruption layer

**Problem.** A legacy or third-party model (codes, formats, odd names) leaks into new code and shapes its design.

    domain --> CustomerRepository (our language) <-- LegacyAdapter --> legacy CRM

Run: `go run ./design-patterns/distributed-and-microservices/anti-corruption-layer`

**Use when** the foreign model is very different or unreliable, especially during a migration.

**Do not use when** the two models already agree. Criticism: mapping code to maintain, and it can become a permanent shim around a system that should be retired.

**vs Adapter (GoF).** An adapter converts one interface; an ACL protects a whole domain model and usually contains several adapters.

**Idiomatic Go.** Define the interface where it is consumed and implement it in a package that owns the foreign types.

**Seen in.** <https://microservices.io/patterns/refactoring/anti-corruption-layer.html>, <https://learn.microsoft.com/en-us/azure/architecture/patterns/anti-corruption-layer>. The term comes from Domain-Driven Design.
