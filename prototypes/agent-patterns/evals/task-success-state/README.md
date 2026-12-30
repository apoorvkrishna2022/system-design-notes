# Task success by end-state check

Ignore what the agent says; look at what it left in the database.

```
go run ./agent-patterns/evals/task-success-state            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/task-success-state/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
gold actions -> apply to a copy of the seed -> goal state
fresh seed -> agent + tools (max 6 turns) -> final state, final reply
diff(final state, goal state) == empty  AND  required facts in reply -> success
```

## When to use it

The agent changes something: orders, tickets, files, bookings. It accepts any route to the right result.

**When not:** there is no inspectable state (open-ended writing), or you cannot reset the environment between trials. It cannot see a forbidden step that left no trace.

**Cost in model calls:** the agent's own calls only. Grading is free.

## The naive eval that gets fooled

"The reply says cancelled" believes an agent that never called the tool. Checking only the target order passes an agent that also cancelled a second order.

**Failure handling:** the shop rules reject changing a shipped order and the agent reads that error. An endless loop stops at the turn limit and whatever state it left is still graded.

## Layout (dependencies point downwards)

```
main.go
internal/demo        seed data, task, five scripted agents
internal/service     shop rules and tools, agent loop, graders, diff
internal/repository  Orders interface, in-memory (fresh per trial)
internal/domain      Order, Task, Action
```

Reading order: `domain/domain.go`, `service/shop.go`, `service/grade.go`.

**Built from scratch:** the environment, goal construction and state diff.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- [tau-bench](https://arxiv.org/abs/2406.12045) compares the database state at the end of a conversation with the annotated goal state.
- [AgentDojo](https://arxiv.org/abs/2406.13352) is a tool-using agent benchmark with stateful environments.
- Anthropic's [post on agent evals](https://anthropic.com/engineering/demystifying-evals-for-ai-agents) uses the flight-booking case: check that the reservation exists, not that the agent said so.

## Things to try

1. Add an address-change action to the task.
2. Reuse one repository across trials and watch results contaminate each other.
3. Change the refund total to 25 and see why substring checks on the reply are fragile.

## Simplified

The reply check is a substring match. Orders are never created or deleted, so the diff compares row by row. One task, one trial each; see repeated-trial evals for reliability.
