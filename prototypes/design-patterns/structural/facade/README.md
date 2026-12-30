# Facade

Run from `prototypes/`: `go run ./design-patterns/structural/facade`

**Problem.** Placing an order touches inventory, payments and shipping, in order, with undo on failure. If every client does that itself, one copy eventually forgets a step.

```
web  --\                         /-> Inventory
        checkout.Service ------->  -> Payments
mobile-/   PlaceOrder()          \-> Shipping
```

Read: `internal/subsystems`, `internal/checkout`, then `main.go`.

**Use when** several clients repeat the same multi-step use of a complex subsystem.

**Do not use when** it would only forward one call to one object. Common criticism: facades grow into "god services" that every feature edits; split them by use case. A facade does not forbid direct subsystem access; that needs package visibility or network rules.

**Idiomatic Go.** A struct with a few use-case methods; `internal/` directories enforce what outsiders may import.

**Seen in.** `http.Get` hides client, transport, DNS, TCP and TLS setup; `os.ReadFile` hides open, size, read and close. API gateways and backend-for-frontend services play the same role between services.

**Facade vs Adapter:** a facade offers a new, simpler interface over many parts; an adapter makes one part fit an interface that already exists.

**Simplified:** compensation lives in memory. A real saga records each step durably and uses idempotency keys, because refunds themselves can fail.
