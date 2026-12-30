# Hierarchical teams

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/hierarchical-teams
go test -race ./agent-patterns/multi-agent/hierarchical-teams/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
                 [director]
                 /        \
      [research-lead]   [writing-lead]  (sub-budget: 3 calls)
        /       \          /       \
   [demand]  [rivals]  [drafter]  [editor]
   plans go down, reports come up
```

## When to use it

Use: More workers than one router can describe well, grouped into areas with their own context.

Avoid: Small problems. Each level adds a plan call and a summary call, and detail is lost at every summary.

Cost in model calls: 2 per manager (plan, summary) plus the workers. The demo makes 9.

## Failure case and handling

The writing team is one call short of its sub-budget, so its lead fails and the director is told. Note that the drafts already written are lost: real systems should return partial work. A cyclic org chart is rejected when built, and a manager cannot assign work to someone who is not a direct report.

## Code

```
hierarchical-teams/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.OrgChart`, `repository.Reports`, `service.Org`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [LangChain reference: langgraph-supervisor](https://reference.langchain.com/python/langgraph-supervisor)
- [Anthropic: How we built our multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system)
