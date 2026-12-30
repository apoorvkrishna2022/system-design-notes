# Flyweight

Run from `prototypes/`: `go run ./design-patterns/structural/flyweight`

**Problem.** A log pipeline holds many events. User agent, OS and region repeat endlessly, yet each event stores its own copy.

```
Event{status, bytes, *Client} --\
Event{status, bytes, *Client} ----> Client{ua, os, region}   (one per distinct value)
Event{status, bytes, *Client} --/         ^ created only by Factory.Get
```

Intrinsic state (shared, immutable) goes in `Client`; extrinsic state (per event) stays in `Event`. Read: `intern.go`, then `main.go`.

**Use when** there are very many objects, few distinct values among the shared part, and a heap profile shows memory matters.

**Do not use when** values are mostly unique: the pool costs memory and saves none. Common criticism: premature optimisation; shared objects must never be mutated (Go cannot enforce it through a pointer); the pool here never evicts, so attacker-controlled user agents could grow it without bound.

**Idiomatic Go.** The stdlib [`unique`](https://pkg.go.dev/unique) package does canonicalisation: `unique.Make` returns a handle, equal for equal values, safe for concurrent use. The factory here is hand-written so you can see the mechanism; prefer `unique` in real code.

**Seen in.** `unique`; string interning in parsers and metric label sets. `sync.Pool` is *not* a flyweight: it reuses objects one user at a time, it does not share them.
