# Durable execution: checkpoint and resume

An agent run can last minutes or days. If the process dies, you must not pay for the model calls again, and you must not repeat side effects.

The default run uses a **scripted fake model** (replies written in advance); journal, replay, crash and gateway behaviour are real code.

```
go run ./agent-patterns/control-and-runtime/durable-execution
```

```
 workflow code: summarise -> charge -> notify
                   |           |         |
                Activity: in journal? yes -> return saved result (no call)
                                      no  -> run it, append + fsync, continue
```

```
main.go              wiring, workflow, fake payment gateway, scenarios
internal/domain      Event and errors                         (imports no layer)
internal/repository  Journal interface; Memory, File          -> domain
internal/service     Run and Activity (replay engine)         -> repository interface, domain
```

The crux: a crash *between* a side effect and its journal entry forces a retry. Activities are **at least once**; the idempotency key (workflow id + step number) is what makes the effect happen once. The remote system must support it.

The rule: workflow code must be deterministic. A changed input or step is reported instead of mixing old results with new code.

**Use it** for long, costly or side-effecting runs. **Do not** for a single short call.

**Cost:** no extra model calls; replays are free. One disk write per step, and the history keeps growing.

**Real products:** [Temporal](https://docs.temporal.io/ai) records an event history and replays it; see [Pydantic AI with Temporal](https://temporal.io/blog/build-durable-ai-agents-pydantic-ai-and-temporal).

Simplified: one process per workflow (no leases or locks), and no timers or versioning.
