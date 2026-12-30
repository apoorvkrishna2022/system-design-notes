# Command

**Problem.** Wallet operations need an audit trail, rollback of half-finished transfers, and replay. A direct method call leaves nothing behind to do any of that with.

```
caller -> Invoker.Do(cmd) -> cmd.Execute(Wallets)
              |-- journal: [Transfer, Transfer]  --> Replay / UndoLast
```

Run: `go run ./design-patterns/behavioral/command`

**Use when** an operation must be queued, scheduled, logged, retried, replayed or undone.

**Do not use when** you only need to call a function now. Criticism: one type per operation is a lot of ceremony, and undo is often not truly possible (you cannot unsend an email; you issue a compensating action).

**Limits of this prototype.** In memory, single goroutine, no crash safety. A real journal is written durably before applying, and commands carry IDs so replay is idempotent.

**Idiomatic Go.** A closure (`func() error`) is a command when you only need to defer it. Use a plain struct when it must be serialized.

**Real systems.** Raft replicates a log of commands that each server's state machine executes in order ([paper](https://www.scs.stanford.edu/~zyedidia/docs/papers/raft.pdf)). In Go, `exec.Cmd` packages a process invocation as a value you configure first and run later.
