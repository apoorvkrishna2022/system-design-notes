# Mixture of agents

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/mixture-of-agents
go test -race ./agent-patterns/multi-agent/mixture-of-agents/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
question -> generalist  dba  hasty  rogue        layer 1 (parallel)
                 \       |     |     /
               refiner-1        refiner-2          layer 2 (parallel)
                        \      /
                       aggregator -> answer
```

## When to use it

Use: Quality matters more than latency and cost, and diverse prompts or models make different mistakes.

Avoid: Low latency or cost budgets, or proposers that all fail the same way.

Cost in model calls: (agents in every layer) + 1. The demo makes 7.

## Failure case and handling

One proposer is truncated and skipped; below a quorum of 2 the run aborts. One proposal tries to give orders: proposals are passed as quoted strings and the aggregator is told not to obey them. The scripted aggregator drops it by a keyword rule, which is NOT a defence a real system can rely on.

## Code

```
mixture-of-agents/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Proposals`, `service.Mixture`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [Wang et al., Mixture-of-Agents](https://arxiv.org/abs/2406.04692)
