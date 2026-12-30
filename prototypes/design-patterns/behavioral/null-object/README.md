# Null Object

Not one of the GoF patterns, but very common in backends.

**Problem.** Cache and metrics are optional. Representing "absent" as nil needs a check at every use, and one missed check panics on a rare path.

```
Service --> Cache interface  --> MapCache | NoCache (always miss)
        --> Metrics interface --> Counter | NoMetrics (ignore)
```

Run: `go run ./design-patterns/behavioral/null-object`

**Use when** "do nothing" is a correct behaviour for a missing collaborator.

**Do not use when** absence matters. A no-op payment gateway or auth checker hides a serious misconfiguration; fail at startup instead. Criticism: silent no-ops make "why are there no metrics?" harder to debug.

**Idiomatic Go.** Make the zero value useful, or fill defaults in the constructor (functional options here).

**Real systems.** `io.Discard`, `slog.DiscardHandler`, and `http.NoBody` in the standard library are null objects (see `go doc io.Discard`).
