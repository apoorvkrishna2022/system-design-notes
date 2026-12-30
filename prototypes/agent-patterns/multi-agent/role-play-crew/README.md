# Role-play crew

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/role-play-crew
go test -race ./agent-patterns/multi-agent/role-play-crew/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
[researcher]  --notes-->  [writer]  --copy-->  [editor] --> final
 role + goal + backstory      ^ rejected: figure not in notes
```

## When to use it

Use: Content or process work that maps naturally onto job roles with written task descriptions.

Avoid: When roles are decoration: a persona changes tone, it does not add knowledge or enforce anything.

Cost in model calls: One per task plus retries. The demo makes 4.

## Failure case and handling

The writer, told to be exciting, invents "10000 happy riders". The check rejects any figure absent from the notes. It catches digits only, not invented words such as "happy riders".

## Code

```
role-play-crew/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Outputs`, `service.Crew`, `service.NoNewNumbers`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [CrewAI docs: sequential process](https://docs.crewai.com/en/learn/sequential-process.md)
- [MetaGPT paper](https://arxiv.org/abs/2308.00352)
- [ChatDev paper](https://arxiv.org/abs/2307.07924)
