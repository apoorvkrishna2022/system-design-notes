# Graceful shutdown (drain)

**Problem.** Every deploy or scale-down kills a process that is in the middle of work.

```
SIGTERM -> not ready -> refuse new work -> wait for in-flight (bounded) -> exit
```

Run: `go run ./design-patterns/resilience/graceful-shutdown`. Files: `worker.go`, `main.go`.

**Use it** in every server and worker.

**Limits.** It cannot help with `kill -9`, OOM or power loss, so work must still be recoverable (durable queue, idempotency). The grace period must be shorter than the orchestrator's kill timeout.

**Idiomatic Go.** `signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)` then `http.Server.Shutdown(ctx)`. `Shutdown` does not wait for hijacked connections such as WebSockets; close those yourself.

**Reading.** [VictoriaMetrics: Graceful shutdown in Go](https://victoriametrics.com/blog/go-graceful-shutdown/)
