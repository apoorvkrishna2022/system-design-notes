# Replanning

Execute a plan and, when an observation contradicts it, plan the remaining work again.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/replanning          # offline, free
go run ./agent-patterns/planning/replanning -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/replanning
```

## Control flow

```
goal -> planner -> plan -> run step -> ok? --yes--> next step ... done
            ^                     |no
            |                     v
            +---- log of what actually happened   (max 3 replans;
                                                   an identical failed step stops the run)
```

## When to use / not

- Use: the world can differ from the planner's assumptions: stock levels, missing files, flaky services.
- Avoid: steps with side effects that cannot be repeated or undone safely without idempotency keys or compensation.

## Cost in model calls

1 + one per replan, at most 4. Steps here carry their own arguments, so running them costs no model calls.

## Failure case in the demo

A planner that keeps sending the step that just failed is stopped by the program. Totals are read from the inventory repository, never from model text.

## Code (read in this order)

`agent.go` (loop and guards), `warehouse.go` (repository and tool), `main.go`.

`StockRepository` is the inventory service; `memoryStock` is the in-process stand-in for a database.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [LangChain: planning agents](https://www.langchain.com/blog/planning-agents): the basic plan-and-execute agent re-plans after execution if needed.
- Note the guard is deliberately simple: a transient error that would succeed on retry should be retried by the tool, not by the planner.
