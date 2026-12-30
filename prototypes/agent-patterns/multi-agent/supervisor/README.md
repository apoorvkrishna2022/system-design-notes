# Supervisor (orchestrator and workers)

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/supervisor
go test -race ./agent-patterns/multi-agent/supervisor/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
user goal
    |
    v
[supervisor] --{"next":"researcher"}--> [researcher] --+
    ^   |                                              |
    |   +-----{"next":"analyst"}-----> [analyst] ------+
    |                                                  |
    +------------------- ledger <----------------------+
    |
    +--{"next":"FINISH"}--> answer
```

## When to use it

Use: Distinct specialities with one place that decides order. The next step depends on earlier results.

Avoid: The order is fixed (use a pipeline) or one agent with all the tools is enough. Every step passes through the router, which is a bottleneck.

Cost in model calls: One routing call per step plus the worker's own calls, plus one to finish. The demo makes 8. The ledger is re-sent every round, so tokens grow with each step.

## Failure case and handling

Supervisor names a worker that does not exist: rejected, written to the ledger, the router tries again. Three rejections or MaxRounds stop the run. A delegation identical to a finished one is refused. A worker error becomes a ledger entry.

## Code

```
supervisor/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Ledger`, `service.Supervisor`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [LangChain docs: supervisor tutorial](https://docs.langchain.com/oss/python/agent-supervisor)
- [Anthropic: How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system)
