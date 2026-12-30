# Debate

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/debate
go test -race ./agent-patterns/multi-agent/debate/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
question -> ada   ben   cy          round 1: independent
              \    |    /
            each reads the others     round 2: revise
                   |
          majority vote, or a code check that outranks it
```

## When to use it

Use: Reasoning questions where independent attempts differ and errors can be spotted by reading another answer.

Avoid: Agents share the same blind spot, or the answer can simply be computed. Agreement is not correctness.

Cost in model calls: debaters x rounds (6 here), stopping early when unanimous.

## Failure case and handling

The one correct agent gives in to two wrong ones: a unanimous wrong answer. When a code check exists, it searches every answer ever proposed, including abandoned ones, and returns the one that passes. Most real questions have no such check.

## Code

```
debate/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Rounds`, `service.Debate`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [Du et al., multiagent debate (ICML 2024)](https://arxiv.org/abs/2305.14325)
