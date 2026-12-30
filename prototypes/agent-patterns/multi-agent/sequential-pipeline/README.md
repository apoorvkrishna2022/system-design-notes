# Sequential pipeline (prompt chaining)

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/sequential-pipeline
go test -race ./agent-patterns/multi-agent/sequential-pipeline/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
note -> [extract] -> gate -> [categorise] -> gate -> [summarise] -> gate -> result
                      | fail: retry once with the reason, then stop
                      each accepted output is stored; a rerun resumes
```

## When to use it

Use: The steps and their order are known in advance and each can be checked.

Avoid: The path depends on what you find, or a later step should change an earlier one.

Cost in model calls: One per stage plus retries. The demo makes 4, and 0 on the rerun.

## Failure case and handling

Extraction silently drops an expense line. The gate adds the items in code, sees 1070 against 1150 and retries with that reason. Without a gate the wrong total would flow to the end.

## Code

```
sequential-pipeline/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Artifacts`, `service.Pipeline`, `service/gates.go`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents)
- [Azure Architecture Center: AI agent orchestration patterns](https://learn.microsoft.com/azure/architecture/ai-ml/guide/ai-agent-design-patterns)
- [MetaGPT paper](https://arxiv.org/abs/2308.00352)
