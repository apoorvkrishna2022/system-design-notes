# Context cancellation and graceful shutdown

**Problem.** Every deploy kills the process mid-request: customers see errors and queued receipts vanish.

    signal -> stop accepting -> finish in-flight -> drain queue -> exit
                        (ctx deadline: cancel whatever is left)

Run: `go run ./design-patterns/concurrency/graceful-shutdown` (add `-wait` to try Ctrl-C).

**Use when** always, for any long-running server or worker.
**Watch out:** give a deadline shorter than your orchestrator's kill timeout; shutdown cannot save you from `kill -9` or a crash, so important jobs still need durable storage and idempotency. Do not store a `context.Context` in structs as a habit; this `App` does only to own its lifetime. Do not pass optional parameters through context values.
**Idiomatic Go.** `signal.NotifyContext`, `http.Server.Shutdown`, `ctx` as the first parameter.
**Seen in** [`net/http.Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown); process managers that send SIGTERM and later SIGKILL.
