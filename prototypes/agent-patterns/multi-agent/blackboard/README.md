# Blackboard

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/blackboard
go test -race ./agent-patterns/multi-agent/blackboard/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
                +----------- blackboard -----------+
                | alert, latency, errors, cause, fix |
                +----------------------------------+
                  ^ post          | read
            [metrics] [logs] [correlator] [fixer]
      controller: run any source whose inputs are present
```

## When to use it

Use: The solving order depends on what has been found, and contributors should not know about each other. New sources plug in without rewiring.

Avoid: A fixed flow: a pipeline says the same thing more clearly. Here the controller is rule-based code; LLM-driven controllers add a call per selection.

Cost in model calls: One per contribution plus retries. The demo makes 5.

## Failure case and handling

A source writes a key it does not own: rejected. A source that fails twice is disabled; if the goal is then unreachable the run reports a stall instead of spinning. Posted keys are write-once.

## Code

```
blackboard/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Board`, `service.Controller`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [LLM multi-agent systems on a blackboard architecture](https://arxiv.org/html/2507.01701v1)
- [Blackboard system for information discovery in data science](https://arxiv.org/pdf/2510.01285)
