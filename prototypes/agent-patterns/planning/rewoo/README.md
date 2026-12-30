# ReWOO (Reasoning WithOut Observation)

The planner writes all tool calls up front with placeholders for results it has not seen.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/rewoo          # offline, free
go run ./agent-patterns/planning/rewoo -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/rewoo
```

## Control flow

```
task -> planner:   #E1 = price[apple]
                    #E2 = price[pear]
                    #E3 = sum[#E1, #E2]
        -> parse and validate the whole plan
        -> worker (no model): run in order, substituting #E values
        -> solver: task + all evidence -> answer
```

## When to use / not

- Use: tool sequences you can predict, where token cost matters: the history is not resent after every tool call.
- Avoid: tasks where the next call depends on reading the previous result. A fixed plan cannot adapt.

## Cost in model calls

Exactly 2, however many tools run.

## Failure case in the demo

A lookup fails: the error text becomes the evidence, the dependent sum fails too and the solver says so. A plan that references undefined evidence is rejected before any tool runs. Substituted evidence is JSON encoded, so tool output cannot add arguments.

## Code (read in this order)

`agent.go` (parser, worker, solver), `main.go`.

No repository layer: nothing outlives the run.

Built from scratch: the control flow and its guards. Borrowed: `regexp` to parse plan lines, `encoding/json`, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [ReWOO paper, arXiv 2305.18323](https://arxiv.org/pdf/2305.18323): reports about 5x token efficiency and a 4% accuracy gain on HotpotQA.
- [LangChain: planning agents](https://www.langchain.com/blog/planning-agents)
