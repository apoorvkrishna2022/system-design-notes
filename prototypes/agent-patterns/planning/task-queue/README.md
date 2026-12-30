# Task-queue agent (BabyAGI style)

A self-filling backlog: execute the top task, create follow-ups, reprioritise.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/task-queue          # offline, free
go run ./agent-patterns/planning/task-queue -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/task-queue
```

## Control flow

```
objective -> queue (max-heap)
   loop (max 6 rounds): pop -> executor -> creator adds tasks (de-duplicated, capped at 6)
                                        -> prioritiser re-ranks
```

## When to use / not

- Use: open-ended exploration where new work is discovered as you go, with a hard budget.
- Avoid: tasks with a clear definition of done: nothing here checks the objective was met.

## Cost in model calls

Up to 3 per executed task; at most 18.

## Failure case in the demo

A creator that always invents more work: the cap drops tasks and the round limit ends the run. Duplicates of finished work are refused (exact match after case and spacing only).

## Code (read in this order)

`queue.go` (hand-written heap), `agent.go`, `main.go`.

`TaskRepository` is the backlog; `heapQueue` stands in for a durable queue. The prioritiser can change priorities but cannot add or remove tasks.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [IBM: What is BabyAGI?](https://www.ibm.com/think/topics/babyagi): execution, task creation and prioritisation agents around a prioritised list.
