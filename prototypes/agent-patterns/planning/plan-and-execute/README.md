# Plan-and-execute

One call writes the whole plan; an executor then carries out one step at a time.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/plan-and-execute          # offline, free
go run ./agent-patterns/planning/plan-and-execute -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/plan-and-execute
```

## Control flow

```
task -> planner -> [step 1, step 2, ... step n] -> check plan (length, tools exist)
                         |  invalid: send the error back once
                         v
            for each step: executor <-> tool   (max 3 turns, only that step's tool)
                         v
                     answer writer
```

## When to use / not

- Use: multi-step tasks whose steps are predictable, and where a plan you can inspect before anything runs is valuable.
- Avoid: exploratory work where step 2 depends on what step 1 turns up (see `../replanning`).

## Cost in model calls

1 plan + about 2 per tool step (call the tool, report) + 1 answer. The demo makes 9, one of them the rejected plan.

## Failure case in the demo

The first plan uses a tool that does not exist. It is rejected as a whole before any step runs. A test shows a step that never stops calling tools hits its turn limit, and a tool outside the step is refused.

## Code (read in this order)

`agent.go` (the pattern), `main.go` (tools and script).

No repository layer: nothing outlives the run.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [LangChain: planning agents](https://www.langchain.com/blog/planning-agents) describes this design and notes it is still limited by serial tool calls.
- [Plan-and-Solve prompting](https://arxiv.org/abs/2305.04091): the single-prompt ancestor, plan first and then carry out the subtasks.
