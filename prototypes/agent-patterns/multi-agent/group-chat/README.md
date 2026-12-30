# Group chat with a manager

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/group-chat
go test -race ./agent-patterns/multi-agent/group-chat/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
          +--> [manager] -- picks --> writer | critic
          |                              |
          +------- shared transcript <---+
   ends when the critic says APPROVED, or at MaxTurns
```

## When to use it

Use: Iterative refinement where each participant must see everything, such as maker and checker.

Avoid: Many participants or long chats: every turn re-reads the whole transcript.

Cost in model calls: 2 per turn (manager pick, speaker). The demo makes 8.

## Failure case and handling

The manager picks the writer twice in a row. Unknown or repeated picks fall back to round robin. Only the approver's APPROVED counts, so a writer cannot approve itself.

## Code

```
group-chat/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Transcript`, `service.Chat`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [AutoGen paper (GroupChat)](https://arxiv.org/pdf/2308.08155)
- [Azure Architecture Center: AI agent orchestration patterns](https://learn.microsoft.com/azure/architecture/ai-ml/guide/ai-agent-design-patterns)
